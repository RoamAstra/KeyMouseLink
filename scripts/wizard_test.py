"""Exercise the real setup flow with simulated hardware, without touching saved preferences."""
import os
import shutil
import subprocess
import sys
import tempfile
from pathlib import Path
from playwright.sync_api import sync_playwright, expect


def run(exe,home):
    proc = subprocess.Popen([exe,"--demo","--wizard","--no-open"],text=True,
                            stdout=subprocess.PIPE,env=dict(os.environ,HOME=home,XDG_CONFIG_HOME=home,APPDATA=home))
    try:
        url=proc.stdout.readline().strip()
        assert url.startswith("http://127.0.0.1:48368/#")
        with sync_playwright() as pw:
            browser=pw.chromium.launch(executable_path=shutil.which("chromium"))
            page=browser.new_page(locale="zh-CN",viewport={"width":1000,"height":780})
            errors=[]
            page.on("pageerror",lambda e:errors.append(str(e)))
            page.goto(url)
            loc=lambda name:page.locator("#"+name)
            click=lambda name:loc(name).click()
            expect(loc("wizard")).to_be_visible()
            expect(loc("panel")).to_be_hidden()
            expect(loc("next")).to_be_disabled()
            loc("here").select_option("17")
            loc("there").select_option("17")
            expect(loc("next")).to_be_disabled()
            loc("there").select_option("18")
            page.screenshot(path="dist/setup-zh.png",full_page=True)
            click("next")
            expect(loc("usbCard")).to_be_visible()
            expect(loc("next")).to_be_disabled()
            click("learn")
            expect(loc("steps")).to_contain_text("切到另一台")
            click("toggle")
            expect(loc("steps")).to_contain_text("移除")
            click("toggle")
            expect(loc("steps")).to_contain_text("候选")
            click("next")
            expect(loc("summary")).to_contain_text("HDMI 1 ⇄ HDMI 2")
            click("prev")
            expect(loc("device")).to_have_value("receiver")
            click("next")
            expect(loc("active")).not_to_be_checked()
            loc("active").check()
            click("save")
            expect(loc("complete")).to_be_visible()
            expect(loc("finishedText")).to_contain_text("已开启")
            expect(loc("panel")).to_be_hidden()
            click("edit")
            expect(loc("mode")).to_contain_text("联动中")
            expect(loc("source")).to_contain_text("HDMI 1")
            click("toggle")
            expect(loc("source")).to_contain_text("HDMI 2",timeout=7000)
            page.goto(url.replace("/#","/?check=1#"))
            expect(loc("guide")).to_be_visible()
            click("closeGuide")
            click("quit")
            expect(loc("error")).to_contain_text("已退出")
            assert not errors,errors
            browser.close()
        assert proc.wait(timeout=5)==0
        assert not list(Path(home).rglob("config.json"))
        print("Wizard and on-demand test guide OK")
    finally:
        if proc.poll() is None:
            proc.terminate()
            proc.wait(timeout=5)


if __name__=="__main__":
    with tempfile.TemporaryDirectory() as home:
        run(sys.argv[1],home)
