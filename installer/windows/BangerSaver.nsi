; Banger Saver - Windows installer (NSIS 3)
;
;   makensis -DVERSION=1.2 -DEXE="path\to\Banger Saver.exe" -DOUTFILE="Banger Saver 1.2 Setup.exe" installer\windows\BangerSaver.nsi
;
; Silent install / uninstall (used by the automated tests):
;   "Banger Saver 1.2 Setup.exe" /S
;   "C:\Program Files\Venus Fly\Banger Saver\Uninstall Banger Saver.exe" /S

Unicode true
ManifestDPIAware true
SetCompressor /SOLID lzma

!ifndef VERSION
  !define VERSION "1.2"
!endif
!ifndef EXE
  !define EXE "..\..\dist\Banger Saver\Banger Saver.exe"
!endif
!ifndef OUTFILE
  !define OUTFILE "..\..\dist\Banger Saver ${VERSION} Setup.exe"
!endif

!define PRODUCT     "Banger Saver"
!define PUBLISHER   "Venus Fly"
!define URL         "https://venusflydubz.com"
!define UNINST_KEY  "Software\Microsoft\Windows\CurrentVersion\Uninstall\Banger Saver"
!define VERB_KEY    "Software\Classes\SystemFileAssociations\.als\shell\BangerSaver"
!define SMDIR       "$SMPROGRAMS\Banger Saver"

!include "MUI2.nsh"
!include "x64.nsh"
!include "LogicLib.nsh"
!include "FileFunc.nsh"

Name "${PRODUCT} ${VERSION}"
Caption "${PRODUCT} ${VERSION} Setup"
UninstallCaption "Uninstall ${PRODUCT}"
OutFile "${OUTFILE}"
RequestExecutionLevel admin
InstallDir "$PROGRAMFILES64\Venus Fly\Banger Saver"
ShowInstDetails show
ShowUninstDetails show
BrandingText "${PUBLISHER}  |  ${PRODUCT} ${VERSION}"

VIProductVersion "${VERSION}.0.0"
VIAddVersionKey "ProductName" "${PRODUCT}"
VIAddVersionKey "CompanyName" "${PUBLISHER}"
VIAddVersionKey "FileDescription" "${PRODUCT} ${VERSION} Setup"
VIAddVersionKey "FileVersion" "${VERSION}"
VIAddVersionKey "ProductVersion" "${VERSION}"
VIAddVersionKey "LegalCopyright" "(c) 2026 ${PUBLISHER}"

Var UpgradeText

; ---------------------------------------------------------------- look (matte black + ice blue)
!define MUI_ICON "..\..\res\banger.ico"
!define MUI_UNICON "..\..\res\banger.ico"
!define MUI_BGCOLOR "0F1115"
!define MUI_TEXTCOLOR "E6EAF0"
!define MUI_WELCOMEFINISHPAGE_BITMAP "art\sidebar.bmp"
!define MUI_UNWELCOMEFINISHPAGE_BITMAP "art\sidebar.bmp"
!define MUI_HEADERIMAGE
!define MUI_HEADERIMAGE_RIGHT
!define MUI_HEADERIMAGE_BITMAP "art\header.bmp"
!define MUI_HEADERIMAGE_UNBITMAP "art\header.bmp"
!define MUI_ABORTWARNING
!define MUI_UNABORTWARNING
!define MUI_COMPONENTSPAGE_SMALLDESC

; ---------------------------------------------------------------- pages
!define MUI_WELCOMEPAGE_TITLE "Banger Saver ${VERSION}"
!define MUI_WELCOMEPAGE_TEXT "Rescues Ableton Live projects that won't open - the $\"Non-unique list ids$\" and $\"The document is corrupt$\" errors.$\r$\n$\r$\nBanger Saver never changes your original file. Repairs are saved as a new $\"_fixed$\" copy next to it.$\r$\n$\r$\n$UpgradeText$\r$\n$\r$\nHave your serial key ready - it's in your purchase email."
!define MUI_PAGE_CUSTOMFUNCTION_LEAVE WaitForAppClosed
!insertmacro MUI_PAGE_WELCOME
!insertmacro MUI_PAGE_LICENSE "..\EULA.txt"
!insertmacro MUI_PAGE_COMPONENTS
!insertmacro MUI_PAGE_DIRECTORY
!insertmacro MUI_PAGE_INSTFILES
!define MUI_FINISHPAGE_TITLE "Banger Saver is ready"
!define MUI_FINISHPAGE_TEXT "1.  Open Banger Saver and paste the serial key from your purchase email, then click Activate. (Once per computer.)$\r$\n$\r$\n2.  Drag the .als file that Ableton says is corrupt onto the window - or right-click it and choose $\"Fix with Banger Saver$\".$\r$\n$\r$\n3.  Open the new $\"_fixed$\" copy in Ableton."
!define MUI_FINISHPAGE_RUN
!define MUI_FINISHPAGE_RUN_TEXT "Open Banger Saver now"
!define MUI_FINISHPAGE_RUN_FUNCTION LaunchApp
!define MUI_FINISHPAGE_SHOWREADME "$INSTDIR\HOW TO USE Banger Saver.txt"
!define MUI_FINISHPAGE_SHOWREADME_TEXT "Show the how-to guide"
!define MUI_FINISHPAGE_SHOWREADME_NOTCHECKED
!define MUI_FINISHPAGE_LINK "venusflydubz.com"
!define MUI_FINISHPAGE_LINK_LOCATION "${URL}"
!define MUI_FINISHPAGE_LINK_COLOR "20A0F0"
!define MUI_FINISHPAGE_NOREBOOTSUPPORT
!insertmacro MUI_PAGE_FINISH

!define MUI_PAGE_CUSTOMFUNCTION_LEAVE un.WaitForAppClosed
!insertmacro MUI_UNPAGE_CONFIRM
!insertmacro MUI_UNPAGE_INSTFILES

!insertmacro MUI_LANGUAGE "English"

; ---------------------------------------------------------------- helpers
; Banger Saver must be closed so its .exe can be replaced or removed.
!macro APP_CHECK UN
Function ${UN}WaitForAppClosed
  check:
    FindWindow $0 "BangerSaverWindow"
    ${If} $0 <> 0
      MessageBox MB_RETRYCANCEL|MB_ICONEXCLAMATION "Banger Saver is open.$\r$\n$\r$\nClose it, then click Retry." /SD IDCANCEL IDRETRY check
      Abort
    ${EndIf}
FunctionEnd
!macroend
!insertmacro APP_CHECK ""
!insertmacro APP_CHECK "un."

; The installer runs as administrator; open the app as the normal user
; (so drag and drop from Explorer works and the key is saved for this user).
Function LaunchApp
  Exec '"$WINDIR\explorer.exe" "$INSTDIR\Banger Saver.exe"'
FunctionEnd

Function .onInit
  ${IfNot} ${RunningX64}
    MessageBox MB_OK|MB_ICONSTOP "Banger Saver needs 64-bit Windows 10 or 11." /SD IDOK
    Abort
  ${EndIf}
  SetRegView 64
  ReadRegStr $0 HKLM "${UNINST_KEY}" "DisplayVersion"
  ReadRegStr $1 HKLM "${UNINST_KEY}" "InstallLocation"
  ${If} $1 != ""
    StrCpy $INSTDIR $1
  ${EndIf}
  ${If} $0 == ""
    StrCpy $UpgradeText "Banger Saver installs into Program Files and adds it to your Start menu."
  ${ElseIf} $0 == "${VERSION}"
    StrCpy $UpgradeText "Banger Saver ${VERSION} is already installed. Continue to reinstall it."
  ${Else}
    StrCpy $UpgradeText "You have Banger Saver $0. This updates it to ${VERSION} - you won't need to enter your key again."
  ${EndIf}
  ${If} ${Silent}
    Call WaitForAppClosed
  ${EndIf}
FunctionEnd

; ---------------------------------------------------------------- sections
Section "!Banger Saver" SecApp
  SectionIn RO
  SetRegView 64
  SetOverwrite on
  SetOutPath "$INSTDIR"
  File "/oname=Banger Saver.exe" "${EXE}"
  File "/oname=HOW TO USE Banger Saver.txt" "..\..\docs\HOW TO USE Banger Saver.txt"
  File "/oname=License Agreement.txt" "..\EULA.txt"
  WriteUninstaller "$INSTDIR\Uninstall Banger Saver.exe"

  ; Start menu
  SetShellVarContext all
  CreateDirectory "${SMDIR}"
  CreateShortcut "${SMDIR}\Banger Saver.lnk" "$INSTDIR\Banger Saver.exe" "" "$INSTDIR\Banger Saver.exe" 0
  CreateShortcut "${SMDIR}\How to use Banger Saver.lnk" "$INSTDIR\HOW TO USE Banger Saver.txt"
  CreateShortcut "${SMDIR}\Uninstall Banger Saver.lnk" "$INSTDIR\Uninstall Banger Saver.exe"

  ${GetSize} "$INSTDIR" "/S=0K" $0 $1 $2
  WriteRegStr HKLM "${UNINST_KEY}" "DisplayName" "Banger Saver"
  WriteRegStr HKLM "${UNINST_KEY}" "DisplayVersion" "${VERSION}"
  WriteRegStr HKLM "${UNINST_KEY}" "Publisher" "${PUBLISHER}"
  WriteRegStr HKLM "${UNINST_KEY}" "URLInfoAbout" "${URL}"
  WriteRegStr HKLM "${UNINST_KEY}" "Comments" "Rescues Ableton Live projects that won't open"
  WriteRegStr HKLM "${UNINST_KEY}" "DisplayIcon" "$INSTDIR\Banger Saver.exe"
  WriteRegStr HKLM "${UNINST_KEY}" "InstallLocation" "$INSTDIR"
  WriteRegStr HKLM "${UNINST_KEY}" "UninstallString" "$\"$INSTDIR\Uninstall Banger Saver.exe$\""
  WriteRegStr HKLM "${UNINST_KEY}" "QuietUninstallString" "$\"$INSTDIR\Uninstall Banger Saver.exe$\" /S"
  WriteRegDWORD HKLM "${UNINST_KEY}" "NoModify" 1
  WriteRegDWORD HKLM "${UNINST_KEY}" "NoRepair" 1
  WriteRegDWORD HKLM "${UNINST_KEY}" "EstimatedSize" $0
SectionEnd

Section "Right-click .als files: $\"Fix with Banger Saver$\"" SecVerb
  SetRegView 64
  WriteRegStr HKLM "${VERB_KEY}" "" "Fix with Banger Saver"
  WriteRegStr HKLM "${VERB_KEY}" "Icon" "$\"$INSTDIR\Banger Saver.exe$\",0"
  WriteRegStr HKLM "${VERB_KEY}\command" "" "$\"$INSTDIR\Banger Saver.exe$\" $\"%1$\""
SectionEnd

Section "Desktop shortcut" SecDesk
  SetShellVarContext all
  CreateShortcut "$DESKTOP\Banger Saver.lnk" "$INSTDIR\Banger Saver.exe" "" "$INSTDIR\Banger Saver.exe" 0
SectionEnd

!insertmacro MUI_FUNCTION_DESCRIPTION_BEGIN
  !insertmacro MUI_DESCRIPTION_TEXT ${SecApp} "The Banger Saver app, how-to guide and Start menu shortcuts (required)."
  !insertmacro MUI_DESCRIPTION_TEXT ${SecVerb} "Right-click any .als file and choose $\"Fix with Banger Saver$\" (Windows 11: Show more options)."
  !insertmacro MUI_DESCRIPTION_TEXT ${SecDesk} "A Banger Saver shortcut on your desktop. Drop .als files on it to check them."
!insertmacro MUI_FUNCTION_DESCRIPTION_END

; ---------------------------------------------------------------- uninstall
Function un.onInit
  SetRegView 64
  ${If} ${Silent}
    Call un.WaitForAppClosed
  ${EndIf}
FunctionEnd

Section "Uninstall"
  SetRegView 64
  Delete "$INSTDIR\Banger Saver.exe"
  Delete "$INSTDIR\HOW TO USE Banger Saver.txt"
  Delete "$INSTDIR\License Agreement.txt"
  Delete "$INSTDIR\Uninstall Banger Saver.exe"
  RMDir "$INSTDIR"
  RMDir "$PROGRAMFILES64\Venus Fly"
  SetShellVarContext all
  Delete "${SMDIR}\Banger Saver.lnk"
  Delete "${SMDIR}\How to use Banger Saver.lnk"
  Delete "${SMDIR}\Uninstall Banger Saver.lnk"
  RMDir "${SMDIR}"
  Delete "$DESKTOP\Banger Saver.lnk"
  DeleteRegKey HKLM "${VERB_KEY}"
  DeleteRegKey HKLM "${UNINST_KEY}"
  ; Your activation (%AppData%\Banger Saver\license.key) is kept, so
  ; reinstalling doesn't ask for your key again. Your songs are never touched.
SectionEnd
