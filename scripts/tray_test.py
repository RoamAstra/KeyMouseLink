"""Linux integration test. Run via dbus-run-session with the built executable."""
import json
import os
from pathlib import Path
import re
import subprocess
import sys
import tempfile
import time
import urllib.request


def until(test):
    deadline=time.monotonic()+6
    while time.monotonic()<deadline:
        if test():
            return
        time.sleep(.05)
    raise AssertionError("Condition timed out")


def test(exe,home):
    # Never launch a browser. Record only which utility was requested.
    opener=home/"xdg-open"
    opener.write_text("""#!/bin/sh
case "$1" in
 *'?check=1#'*) echo check ;;
 *) echo settings ;;
esac >> "$HOME/requests"
""")
    opener.chmod(0o700)
    env=dict(os.environ,HOME=str(home),XDG_CONFIG_HOME=str(home),PATH=str(home)+":"+os.environ["PATH"])
    appdir=home/"org.keymouselink.community"
    session=appdir/"session-demo"
    requests=home/"requests"
    proc=subprocess.Popen([exe,"--demo","--background"],env=env)
    def bus(method,*args):
        return subprocess.run(["gdbus","call","--session","--dest",f"org.kde.StatusNotifierItem-{proc.pid}-1",
                "--object-path","/StatusNotifierItem/menu","--method","com.canonical.dbusmenu."+method,*args],
                capture_output=True,text=True,timeout=4).stdout
    def layout():
        return bus("GetLayout","0","1","[]")
    def click(label):
        for num,props in re.findall(r"<\((\d+), \{([^}]*)\}", layout()):
            if label in props and "'enabled': <true>" in props:
                assert bus("Event",num,"clicked","<0>","0").strip()=="()"
                return
        raise AssertionError("Missing menu action "+label)
    try:
        until(lambda:session.exists() and "联动运行中" in layout())
        def state():
            req=urllib.request.Request("http://127.0.0.1:48368/state",headers={"X-KeyMouseLink":session.read_text()})
            return json.load(urllib.request.urlopen(req,timeout=2))
        assert not requests.exists()
        click("暂停联动")
        until(lambda:"恢复联动" in layout() and not state()["Config"]["Active"])
        click("切至另一台")
        until(lambda:state()["Displays"][0]["Current"]==15)
        click("切至本机")
        until(lambda:state()["Displays"][0]["Current"]==17)
        click("恢复联动")
        until(lambda:state()["Config"]["Active"])
        assert not requests.exists()
        click("配置…")
        until(lambda:requests.exists() and requests.read_text()=="settings\n")
        click("双向自检")
        until(lambda:requests.read_text()=="settings\ncheck\n")
        assert state()["Check"] is None
        subprocess.run([exe,"--demo"],env=env,check=True,timeout=5)
        until(lambda:requests.read_text()=="settings\ncheck\nsettings\n")
        click("退出")
        assert proc.wait(timeout=5)==0
        assert not session.exists()
        assert not (appdir/"config.json").exists()
        print("Linux DBus menu and silent background mode OK")
    finally:
        if proc.poll() is None:
            proc.terminate()
            proc.wait(timeout=5)


if __name__=="__main__":
    with tempfile.TemporaryDirectory() as d:
        test(sys.argv[1],Path(d))
