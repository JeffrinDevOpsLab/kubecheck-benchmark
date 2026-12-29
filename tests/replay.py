"""Replay each starter patch independently against the supplied Python application."""
from pathlib import Path
import csv, io, json, shutil, sqlite3, subprocess, tempfile, sys, importlib.util, hashlib

root = Path(__file__).resolve().parents[1]

def probe(n, app, db):
    app.migrate(db)
    if n == 1:
        for _ in range(3):
            app.schedule(db, "A", 10)
        p = app.history(db, 2)
        return len(p.rows) + len(app.history(db, 2, p.next_cursor).rows)
    if n == 2:
        app.schedule(db, 'Sales, "West"\nQ1', 1)
        buf = io.StringIO()
        app.write_export(db, buf)
        return list(csv.reader(io.StringIO(buf.getvalue())))[1:] == [['1','Sales, "West"\nQ1','1']]
    if n == 3:
        for _ in range(21):
            app.schedule(db, "A", 1)
        return app.deliver_due(db, "reports", 2)
    if n in (4,5,6):
        doc = (root / f"cases/{n:02}/evidence.md").read_text()
        sites = json.loads(doc.split("```json")[1].split("```")[0])["sites"]
        failures = []
        for site, spec in sites.items():
            if n == 4:
                for worker in spec:
                    try:
                        db.execute(worker["poll_sql"])
                    except sqlite3.OperationalError as exc:
                        if "legacy_format" not in str(exc):
                            raise
                        failures.append(site)
            if n == 5:
                db.execute("DELETE FROM deliveries")
                for _ in range(spec["ready_rows"]):
                    app.schedule(db, "A", 1)
                batches = []
                app.export_to_sink(db, lambda rows: batches.append(len(rows)))
                assert sum(batches) == spec["ready_rows"]
                if max(batches) > spec["max_rows_per_request"]:
                    failures.append(site)
            if n == 6:
                db.execute('DELETE FROM receipts')
                db.execute("DELETE FROM deliveries")
                for _ in range(spec["new_jobs_due_in_window"]):
                    app.schedule(db, "A", 1)
                for queue in spec["subscribed_queues"]:
                    app.deliver_due(db, queue, 2)
                if app.summary(db)["pending"]:
                    failures.append(site)
        return failures
    for i in range(3):
        app.schedule(db, "A", i)
    app.deliver_due(db, "reports", 1)
    if n == 7:
        return db.execute("pragma integrity_check").fetchone()[0], app.summary(db)["pending"]
    return app.summary(db).get("total")

out = root / "evidence"
out.mkdir(exist_ok=True)
expected = [(3,2),(True,False),(21,20),([],["elm"]),([],["cedar"]),([],["elm"]),(("ok",1),("ok",1)),(None,3)]
for n, target in enumerate(expected, 1):
    patch = root / f"cases/{n:02}/change.patch"
    values = []
    with tempfile.TemporaryDirectory() as folder:
        tmp = Path(folder)
        shutil.copy(root/"reports.py", tmp)
        shutil.copytree(root/"migrations", tmp/"migrations")
        for changed in [False, True]:
            if changed:
                subprocess.run(["git","apply","--whitespace=nowarn","-p0",str(patch)],cwd=tmp,check=True)
            spec = importlib.util.spec_from_file_location("sample",tmp/"reports.py")
            app = importlib.util.module_from_spec(spec)
            sys.modules["sample"] = app
            sys.dont_write_bytecode = True
            spec.loader.exec_module(app)
            db = sqlite3.connect(":memory:")
            values.append(probe(n,app,db))
            db.close()
    print(n, values)
    if tuple(values) != target:
        raise RuntimeError((n, values, target))
    (out/f"{n:02}.json").write_text(json.dumps(dict(baseline=values[0], changed=values[1],patchSHA256=hashlib.sha256(patch.read_bytes()).hexdigest()),indent=2))


