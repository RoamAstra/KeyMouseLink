"""Optional smoke test: python3 scripts/ui_test.py path/to/keymouselink"""
import os
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile

from playwright.sync_api import sync_playwright, expect

def panel_fixtures(browser, url):
    """Only the panel is real here. No platform utilities or USB access."""
    page = browser.new_page(locale="en-US", viewport={"width":375, "height":812})
    sample = dict(OS="darwin", Version="fixture", Config={}, ScanError="helper",
                  Devices=[dict(ID="u1",Name="USB abcd:0123"),dict(ID="u2",Name="USB abcd:0123")],
                  Status="idle", Phase="", Demo=False)
    page.route("**/state", lambda route: route.fulfill(json=sample))
    posted=[]
    def action(route):
        posted.append(route.request.post_data_json)
        route.fulfill(json={"error":""})
    page.route("**/action",action)
    page.goto(url)
    expect(page.locator("#installCmd")).to_contain_text("brew install m1ddc")
    expect(page.locator("#device")).not_to_contain_text("abcd")
    page.locator("#advanced").check()
    expect(page.locator("#device")).to_contain_text("abcd")
    page.locator("#advanced").uncheck()
    sample["OS"]="linux"
    expect(page.locator("#installCmd")).to_contain_text("sudo apt install ddcutil")
    sample.update(OS="darwin", ScanError="", Displays=[dict(ID="panel",Name="Office",Current=17)])
    expect(page.locator("#cap")).to_contain_text("m1ddc cannot list")
    sample.update(Phase="choose", Candidates=sample["Devices"])
    expect(page.locator("#relearn")).to_be_visible()
    expect(page.locator("#device")).to_have_value("")
    expect(page.locator("#steps")).to_contain_text("2 matches")
    sample.update(Phase="",Candidates=[],Config=dict(USB="old",Display="panel",Local=17,Other=18,Active=True),
                  USBNotice="usbMoved",USBSuggestion="u1",Devices=sample["Devices"][:1])
    page.reload()
    expect(page.locator("#usbWarning")).to_contain_text("same model")
    expect(page.locator("#mode")).to_contain_text("Check USB")
    expect(page.locator("#usePort")).to_be_visible()
    assert not posted
    page.locator("#usePort").click()
    page.wait_for_load_state()
    sample.update(USBNotice="usbAmbiguous",USBSuggestion="")
    expect(page.locator("#usePort")).to_be_hidden()
    expect(page.locator("#usbWarning")).to_contain_text("Multiple devices")
    assert posted==[dict(Op="confirmPort",Config=dict(USB="u1"))],posted
    sample.update(USBNotice="usbLegacy")
    expect(page.locator("#usbWarning")).to_contain_text("Previous binding")
    assert page.evaluate("document.documentElement.scrollWidth <= innerWidth")
    page.close()


def smoke(executable, home):
    env = dict(os.environ, XDG_CONFIG_HOME=home, HOME=home, APPDATA=home)
    proc = subprocess.Popen([executable, "--demo", "--no-open"], env=env,
                            stdout=subprocess.PIPE, text=True)
    try:
        url = proc.stdout.readline().strip()
        assert url.startswith("http://127.0.0.1:48368/#")
        with sync_playwright() as pw:
            browser = pw.chromium.launch(executable_path=shutil.which("chromium"))
            page = browser.new_page(locale="zh-CN", viewport={"width":1180, "height":960})
            errors = []
            page.on("pageerror", lambda e: errors.append(str(e)))
            page.goto(url)
            loc = lambda name: page.locator("#"+name)
            click = lambda name: loc(name).click()
            def check(name, text, timeout=7500):
                expect(loc(name)).to_contain_text(text,timeout=timeout)
            check("source","HDMI 1")
            panel_fixtures(browser,url)
            page.screenshot(path="dist/demo-zh.png",full_page=True)
            expect(loc("cap")).not_to_contain_text("0x")
            click("advanced")
            check("cap","0x11")
            click("advanced")
            click("check")
            check("guide","12 秒")
            page.screenshot(path="dist/guide-zh.png",full_page=True)
            click("closeGuide")
            check("mode","联动中")
            click("check")
            click("start")
            check("guideStep","第 1 步")
            expect(loc("local")).to_be_disabled()
            click("toggle")
            check("guideStep","第 2 步")
            check("outcomeOut","已发送")
            check("outcomeOut","已确认")
            click("toggle")
            check("guideStep","实际看到")
            check("outcomeBack","已确认")
            check("outcomeBack","DP 1")
            page.reload()
            check("guideStep","实际看到")
            for name,val in (("sawOther","yes"),("sawHere","yes"),("usedMenu","no")):
                loc(name).select_option(val)
            click("submitReport")
            check("guideStep","模拟往返完成")
            check("mode","已暂停")
            page.screenshot(path="dist/check-zh.png",full_page=True)
            click("lang")
            check("guideStep","Simulation completed")
            page.set_viewport_size({"width":375,"height":812})
            assert page.evaluate("document.documentElement.scrollWidth <= innerWidth")
            page.set_viewport_size({"width":1180,"height":960})
            click("lang")
            click("stopCheck")
            expect(loc("report")).to_be_hidden()
            click("check")
            click("start")
            check("guideStep","第 1 步")
            click("stopCheck")
            check("guideStep","停止")
            check("mode","已暂停")
            click("pause")
            check("mode","联动中")
            click("toggle")
            check("source","DP 1")
            click("toggle")
            check("source","HDMI 1")
            check("feedback","已确认")
            # Two HDMI inputs must work without a DP input in either role.
            loc("there").select_option("18")
            click("save")
            check("other","HDMI 2")
            click("toggle")
            check("source","HDMI 2")
            click("toggle")
            check("source","HDMI 1")
            loc("there").select_option("15")
            click("save")
            check("other","DP 1")
            click("learn")
            check("steps","切到另一台")
            expect(loc("local")).to_be_disabled()
            click("toggle")
            check("steps","移除")
            check("source","HDMI 1")
            click("toggle")
            check("steps","候选")
            expect(loc("relearn")).to_be_visible()
            expect(loc("device")).to_have_value("receiver")
            click("reverse")
            click("save")
            check("local","DP 1")
            check("source","HDMI 1")
            click("local")
            check("source","DP 1")
            click("pause")
            check("mode","已暂停")
            click("toggle")
            check("usbState","离开")
            page.wait_for_timeout(1800)
            click("pause")
            check("mode","联动中")
            page.wait_for_timeout(1700)
            check("source","DP 1")
            loc("here").select_option("custom")
            loc("hereCode").fill("0x11")
            click("save")
            check("error","不同")
            loc("hereCode").fill("0x1A")
            click("save")
            click("advanced")
            check("local","VCP 26")
            click("lang")
            check("mode","Active")
            page.set_viewport_size({"width":375,"height":812})
            page.screenshot(path="dist/demo-en-mobile.png",full_page=True)
            assert page.evaluate("document.documentElement.scrollWidth <= innerWidth")
            page.reload()
            check("mode","Active")
            if not loc("advanced").is_checked():
                click("advanced")
            check("local","VCP 26")
            # Previously saved custom codes must remain editable across polls.
            loc("hereCode").fill("0x1B")
            page.wait_for_timeout(1100)
            assert loc("hereCode").input_value()=="0x1B", "poll overwrote custom input"
            click("save")
            check("local","USB-C")
            click("quit")
            check("error","stopped")
            assert not errors, errors
            browser.close()
        assert proc.wait(timeout=5)==0
        assert not list(Path(home).rglob("config.json"))
        print("Demo UI OK")
    finally:
        if proc.poll() is None:
            proc.terminate()
            proc.wait(timeout=5)

if __name__=="__main__":
    with tempfile.TemporaryDirectory() as home:
        smoke(sys.argv[1],home)
