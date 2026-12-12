#import <AppKit/AppKit.h>
#include "folder_darwin.h"
#include "_cgo_export.h"

void chooseFolder(void *window, const char *start, const char *prompt, uintptr_t handle) {
	NSOpenPanel *panel = [NSOpenPanel openPanel];
	panel.canChooseFiles = NO;
	panel.canChooseDirectories = YES;
	panel.allowsMultipleSelection = NO;
	panel.canCreateDirectories = YES;
	panel.prompt = [NSString stringWithUTF8String:prompt];
	if (start[0] != '\0') {
		panel.directoryURL = [NSURL fileURLWithPath:[NSString stringWithUTF8String:start] isDirectory:YES];
	}
	void (^done)(NSModalResponse) = ^(NSModalResponse response) {
		if (response == NSModalResponseOK && panel.URL != nil) {
			folderChosen(handle, (char *)panel.URL.fileSystemRepresentation);
		} else {
			folderChosen(handle, NULL);
		}
	};
	NSWindow *w = (NSWindow *)window;
	if (w != nil) {
		[panel beginSheetModalForWindow:w completionHandler:done];
	} else {
		[panel beginWithCompletionHandler:done];
	}
}
