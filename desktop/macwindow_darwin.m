//go:build darwin

#import <Cocoa/Cocoa.h>
#import <WebKit/WebKit.h>
#import <dispatch/dispatch.h>

extern int goCanQuit(void);

#define L(key) NSLocalizedString(key, nil)

static NSURL *gBaseURL = nil;
static id gDelegate = nil;
static NSString *gLastExternal = nil;
static NSTimeInterval gLastExternalAt = 0;

@interface AppDelegate : NSObject <NSApplicationDelegate, NSWindowDelegate, WKNavigationDelegate, WKUIDelegate>
@property(strong) NSWindow *window;
@property(strong) WKWebView *webView;
@end

@implementation AppDelegate

- (void)buildMenu {
    NSMenu *mainMenu = [[NSMenu alloc] init];

    NSMenuItem *appItem = [[NSMenuItem alloc] init];
    NSMenu *appMenu = [[NSMenu alloc] initWithTitle:L(@"app.name")];
    [appMenu addItemWithTitle:L(@"menu.about") action:@selector(orderFrontStandardAboutPanel:) keyEquivalent:@""];
    [appMenu addItem:[NSMenuItem separatorItem]];

    NSMenuItem *servicesItem = [[NSMenuItem alloc] initWithTitle:L(@"menu.services") action:nil keyEquivalent:@""];
    NSMenu *servicesMenu = [[NSMenu alloc] initWithTitle:L(@"menu.services")];
    servicesItem.submenu = servicesMenu;
    [appMenu addItem:servicesItem];
    [NSApp setServicesMenu:servicesMenu];
    [appMenu addItem:[NSMenuItem separatorItem]];

    [appMenu addItemWithTitle:L(@"menu.hide") action:@selector(hide:) keyEquivalent:@"h"];
    NSMenuItem *hideOthers = [[NSMenuItem alloc] initWithTitle:L(@"menu.hideOthers") action:@selector(hideOtherApplications:) keyEquivalent:@"h"];
    hideOthers.keyEquivalentModifierMask = NSEventModifierFlagCommand | NSEventModifierFlagOption;
    [appMenu addItem:hideOthers];
    [appMenu addItemWithTitle:L(@"menu.showAll") action:@selector(unhideAllApplications:) keyEquivalent:@""];
    [appMenu addItem:[NSMenuItem separatorItem]];
    [appMenu addItemWithTitle:L(@"menu.quit") action:@selector(terminate:) keyEquivalent:@"q"];
    appItem.submenu = appMenu;
    [mainMenu addItem:appItem];

    NSMenuItem *fileItem = [[NSMenuItem alloc] init];
    NSMenu *fileMenu = [[NSMenu alloc] initWithTitle:L(@"menu.file")];
    [fileMenu addItemWithTitle:L(@"menu.close") action:@selector(performClose:) keyEquivalent:@"w"];
    fileItem.submenu = fileMenu;
    [mainMenu addItem:fileItem];

    NSMenuItem *editItem = [[NSMenuItem alloc] init];
    NSMenu *editMenu = [[NSMenu alloc] initWithTitle:L(@"menu.edit")];
    [editMenu addItemWithTitle:L(@"menu.undo") action:@selector(undo:) keyEquivalent:@"z"];
    NSMenuItem *redo = [[NSMenuItem alloc] initWithTitle:L(@"menu.redo") action:@selector(redo:) keyEquivalent:@"Z"];
    [editMenu addItem:redo];
    [editMenu addItem:[NSMenuItem separatorItem]];
    [editMenu addItemWithTitle:L(@"menu.cut") action:@selector(cut:) keyEquivalent:@"x"];
    [editMenu addItemWithTitle:L(@"menu.copy") action:@selector(copy:) keyEquivalent:@"c"];
    [editMenu addItemWithTitle:L(@"menu.paste") action:@selector(paste:) keyEquivalent:@"v"];
    [editMenu addItemWithTitle:L(@"menu.delete") action:@selector(delete:) keyEquivalent:@""];
    [editMenu addItemWithTitle:L(@"menu.selectAll") action:@selector(selectAll:) keyEquivalent:@"a"];
    editItem.submenu = editMenu;
    [mainMenu addItem:editItem];

    NSMenuItem *windowItem = [[NSMenuItem alloc] init];
    NSMenu *windowMenu = [[NSMenu alloc] initWithTitle:L(@"menu.window")];
    [windowMenu addItemWithTitle:L(@"menu.minimize") action:@selector(performMiniaturize:) keyEquivalent:@"m"];
    [windowMenu addItemWithTitle:L(@"menu.zoom") action:@selector(performZoom:) keyEquivalent:@""];
    NSMenuItem *fullScreen = [[NSMenuItem alloc] initWithTitle:L(@"menu.fullScreen") action:@selector(toggleFullScreen:) keyEquivalent:@"f"];
    fullScreen.keyEquivalentModifierMask = NSEventModifierFlagCommand | NSEventModifierFlagControl;
    [windowMenu addItem:fullScreen];
    [windowMenu addItem:[NSMenuItem separatorItem]];
    [windowMenu addItemWithTitle:L(@"menu.bringAllToFront") action:@selector(arrangeInFront:) keyEquivalent:@""];
    windowItem.submenu = windowMenu;
    [mainMenu addItem:windowItem];
    [NSApp setWindowsMenu:windowMenu];

    NSMenuItem *helpItem = [[NSMenuItem alloc] init];
    NSMenu *helpMenu = [[NSMenu alloc] initWithTitle:L(@"menu.help")];
    NSMenuItem *help = [[NSMenuItem alloc] initWithTitle:L(@"menu.helpItem") action:@selector(openHelp:) keyEquivalent:@""];
    help.target = self;
    [helpMenu addItem:help];
    helpItem.submenu = helpMenu;
    [mainMenu addItem:helpItem];
    [NSApp setHelpMenu:helpMenu];

    [NSApp setMainMenu:mainMenu];
}

- (void)openHelp:(id)sender {
    [[NSWorkspace sharedWorkspace] openURL:[NSURL URLWithString:@"https://github.com/Proginji2000/ayn-thor-wifi-fix"]];
}

- (void)applicationDidFinishLaunching:(NSNotification *)notification {
    [self buildMenu];

    NSRect frame = NSMakeRect(0, 0, 1000, 820);
    NSWindowStyleMask style = NSWindowStyleMaskTitled | NSWindowStyleMaskClosable |
                             NSWindowStyleMaskMiniaturizable | NSWindowStyleMaskResizable;
    self.window = [[NSWindow alloc] initWithContentRect:frame styleMask:style backing:NSBackingStoreBuffered defer:NO];
    self.window.title = L(@"app.name");
    self.window.minSize = NSMakeSize(760, 600);
    self.window.tabbingMode = NSWindowTabbingModeDisallowed;
    self.window.collectionBehavior = NSWindowCollectionBehaviorFullScreenPrimary;
    self.window.appearance = [NSAppearance appearanceNamed:NSAppearanceNameAqua];
    self.window.backgroundColor = [NSColor colorWithSRGBRed:0.96 green:0.96 blue:0.97 alpha:1.0];
    self.window.delegate = self;
    if (![self.window setFrameUsingName:@"AYNThorWiFiFixMainWindow"]) {
        [self.window center];
    }
    [self.window setFrameAutosaveName:@"AYNThorWiFiFixMainWindow"];

    WKWebViewConfiguration *config = [[WKWebViewConfiguration alloc] init];
    config.preferences.javaScriptCanOpenWindowsAutomatically = NO;
    WKUserScript *native = [[WKUserScript alloc] initWithSource:@"document.documentElement.classList.add('native');"
                                                  injectionTime:WKUserScriptInjectionTimeAtDocumentStart
                                               forMainFrameOnly:YES];
    [config.userContentController addUserScript:native];

    self.webView = [[WKWebView alloc] initWithFrame:NSZeroRect configuration:config];
    self.webView.navigationDelegate = self;
    self.webView.UIDelegate = self;
    self.webView.allowsBackForwardNavigationGestures = NO;
    if (@available(macOS 12.0, *)) {
        self.webView.underPageBackgroundColor = self.window.backgroundColor;
    }
    self.window.contentView = self.webView;

    [self.window makeKeyAndOrderFront:nil];
    [NSApp activateIgnoringOtherApps:YES];
    if (gBaseURL) {
        [self.webView loadRequest:[NSURLRequest requestWithURL:gBaseURL]];
    }
}

- (BOOL)applicationShouldTerminateAfterLastWindowClosed:(NSApplication *)sender {
    return YES;
}

- (BOOL)applicationSupportsSecureRestorableState:(NSApplication *)app {
    return YES;
}

- (void)showBusyAlert {
    NSAlert *alert = [[NSAlert alloc] init];
    alert.alertStyle = NSAlertStyleWarning;
    alert.messageText = L(@"dialog.busy.title");
    alert.informativeText = L(@"dialog.busy.message");
    [alert addButtonWithTitle:L(@"button.ok")];
    [alert runModal];
}

- (BOOL)windowShouldClose:(NSWindow *)sender {
    if (!goCanQuit()) {
        [self showBusyAlert];
        return NO;
    }
    return YES;
}

- (NSApplicationTerminateReply)applicationShouldTerminate:(NSApplication *)sender {
    if (!goCanQuit()) {
        [self showBusyAlert];
        return NSTerminateCancel;
    }
    return NSTerminateNow;
}

- (BOOL)isLocalURL:(NSURL *)url {
    if (!url || !gBaseURL) {
        return NO;
    }
    return [url.scheme caseInsensitiveCompare:@"http"] == NSOrderedSame &&
           [url.host isEqualToString:gBaseURL.host] &&
           [url.port isEqualToNumber:gBaseURL.port];
}

- (void)openExternal:(NSURL *)url {
    if (!url) {
        return;
    }
    NSTimeInterval now = [NSDate timeIntervalSinceReferenceDate];
    if (gLastExternal && [gLastExternal isEqualToString:url.absoluteString] && now - gLastExternalAt < 1.0) {
        return;
    }
    gLastExternal = url.absoluteString;
    gLastExternalAt = now;
    [[NSWorkspace sharedWorkspace] openURL:url];
}

- (void)webView:(WKWebView *)webView decidePolicyForNavigationAction:(WKNavigationAction *)navigationAction decisionHandler:(void (^)(WKNavigationActionPolicy))decisionHandler {
    NSURL *url = navigationAction.request.URL;
    if ([self isLocalURL:url]) {
        decisionHandler(WKNavigationActionPolicyAllow);
        return;
    }
    // Links use target="_blank"; WebKit may route them through either delegate
    // path, so both open externally with a one-second de-duplication guard.
    if (url && navigationAction.targetFrame == nil) {
        [self openExternal:url];
        decisionHandler(WKNavigationActionPolicyCancel);
        return;
    }
    [self openExternal:url];
    decisionHandler(WKNavigationActionPolicyCancel);
}

- (WKWebView *)webView:(WKWebView *)webView createWebViewWithConfiguration:(WKWebViewConfiguration *)configuration forNavigationAction:(WKNavigationAction *)navigationAction windowFeatures:(WKWindowFeatures *)windowFeatures {
    [self openExternal:navigationAction.request.URL];
    return nil;
}

- (void)webView:(WKWebView *)webView runJavaScriptAlertPanelWithMessage:(NSString *)message initiatedByFrame:(WKFrameInfo *)frame completionHandler:(void (^)(void))completionHandler {
    NSAlert *alert = [[NSAlert alloc] init];
    alert.messageText = L(@"app.name");
    alert.informativeText = message;
    [alert addButtonWithTitle:L(@"button.ok")];
    [alert beginSheetModalForWindow:self.window completionHandler:^(NSModalResponse response) {
        completionHandler();
    }];
}

- (void)webView:(WKWebView *)webView runJavaScriptConfirmPanelWithMessage:(NSString *)message initiatedByFrame:(WKFrameInfo *)frame completionHandler:(void (^)(BOOL))completionHandler {
    NSAlert *alert = [[NSAlert alloc] init];
    alert.alertStyle = NSAlertStyleWarning;
    alert.messageText = L(@"app.name");
    alert.informativeText = message;
    [alert addButtonWithTitle:L(@"button.ok")];
    [alert addButtonWithTitle:L(@"button.cancel")];
    [alert beginSheetModalForWindow:self.window completionHandler:^(NSModalResponse response) {
        completionHandler(response == NSAlertFirstButtonReturn);
    }];
}

@end

void runMacWindow(const char *url) {
    @autoreleasepool {
        if (url) {
            gBaseURL = [NSURL URLWithString:[NSString stringWithUTF8String:url]];
        }
        NSApplication *app = [NSApplication sharedApplication];
        [app setActivationPolicy:NSApplicationActivationPolicyRegular];
        AppDelegate *delegate = [[AppDelegate alloc] init];
        gDelegate = delegate;
        app.delegate = delegate;
        [app run];
    }
}

void stopMacWindow(void) {
    dispatch_async(dispatch_get_main_queue(), ^{
        [NSApp terminate:nil];
    });
}
