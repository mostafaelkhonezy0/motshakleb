// متشقلب: زر الأداة + قائمة اليمين + اختصار بديل (Ctrl/Cmd + Shift + ,)
function fix(tabId) {
  chrome.tabs.sendMessage(tabId, { motshakleb: 'fix' }, () => {
    if (chrome.runtime.lastError) {
      // الصفحة كانت مفتوحة قبل التثبيت: نحقن السكربت ونعيد المحاولة
      const retry = () => setTimeout(() => chrome.tabs.sendMessage(tabId, { motshakleb: 'fix' }, () => void chrome.runtime.lastError), 100);
      if (chrome.scripting && chrome.scripting.executeScript) {
        chrome.scripting.executeScript({ target: { tabId, allFrames: true }, files: ['content.js'] }, () => {
          if (!chrome.runtime.lastError) retry();
        });
      } else {
        // Firefox (manifest v2)
        chrome.tabs.executeScript(tabId, { file: 'content.js', allFrames: true }, () => {
          if (!chrome.runtime.lastError) retry();
        });
      }
    }
  });
}
chrome.runtime.onInstalled.addListener(() => {
  chrome.contextMenus.create({ id: 'motshakleb', title: 'متشقلب: صلّح الكلام', contexts: ['selection', 'editable'] });
});
chrome.contextMenus.onClicked.addListener((info, tab) => { if (tab && tab.id != null) fix(tab.id); });
chrome.commands.onCommand.addListener((cmd) => {
  if (cmd !== 'fix-text') return;
  chrome.tabs.query({ active: true, currentWindow: true }, (tabs) => { if (tabs[0]) fix(tabs[0].id); });
});
