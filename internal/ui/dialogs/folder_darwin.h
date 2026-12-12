#include <stdint.h>

// chooseFolder shows the system's folder panel as a sheet on window, an
// NSWindow, starting in start if it isn't empty, with its choose button
// labelled prompt. It calls folderChosen with handle and the folder chosen,
// or NULL if none was.
void chooseFolder(void *window, const char *start, const char *prompt, uintptr_t handle);
