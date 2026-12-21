// DO NOT EDIT. This is code generated via package:intl/generate_localized.dart
// This is a library that provides messages for a en_US locale. All the
// messages from the main program should be duplicated here with the same
// function name.

// Ignore issues from commonly used lints in this file.
// ignore_for_file:unnecessary_brace_in_string_interps, unnecessary_new
// ignore_for_file:prefer_single_quotes,comment_references, directives_ordering
// ignore_for_file:annotate_overrides,prefer_generic_function_type_aliases
// ignore_for_file:unused_import, file_names, avoid_escaping_inner_quotes
// ignore_for_file:unnecessary_string_interpolations, unnecessary_string_escapes

import 'package:intl/intl.dart';
import 'package:intl/message_lookup_by_library.dart';

final messages = new MessageLookup();

typedef String MessageIfAbsent(String messageStr, List<dynamic> args);

class MessageLookup extends MessageLookupByLibrary {
  String get localeName => 'en_US';

  static String m0(count) => "Bookmarked ${count} articles";

  static String m1(count) => "Comments (${count})";

  static String m2(days) => "${days} days ago";

  static String m3(month, day) => "${month}/${day}";

  static String m4(query) => "No results found for \"${query}\"";

  static String m5(count) => "${count} posts";

  static String m6(count) => "${count} articles";

  static String m7(count) => "Related Articles (${count})";

  static String m8(count) => "${count} related articles";

  static String m9(weeks) => "${weeks} weeks ago";

  static String m10(year, month, day) => "${year}/${month}/${day}";

  final messages = _notInlinedMessages(_notInlinedMessages);
  static Map<String, Function> _notInlinedMessages(_) => <String, Function>{
    "about": MessageLookupByLibrary.simpleMessage("About"),
    "aboutFeature1Desc": MessageLookupByLibrary.simpleMessage(
      "Create, edit and publish content with an intuitive and powerful editor",
    ),
    "aboutFeature1Title": MessageLookupByLibrary.simpleMessage(
      "Content Management",
    ),
    "aboutFeature2Desc": MessageLookupByLibrary.simpleMessage(
      "Built-in internationalization to serve a global audience effortlessly",
    ),
    "aboutFeature2Title": MessageLookupByLibrary.simpleMessage(
      "Multi-language Support",
    ),
    "aboutFeature3Desc": MessageLookupByLibrary.simpleMessage(
      "Seamless experience across Web, iOS, Android and desktop platforms",
    ),
    "aboutFeature3Title": MessageLookupByLibrary.simpleMessage(
      "Cross-platform",
    ),
    "aboutSubtitle": MessageLookupByLibrary.simpleMessage(
      "A collaborative office automation system powered by Go and Flutter",
    ),
    "aboutTechStack": MessageLookupByLibrary.simpleMessage("Built with"),
    "allLoaded": MessageLookupByLibrary.simpleMessage("— All Loaded —"),
    "allPosts": MessageLookupByLibrary.simpleMessage("All Posts"),
    "appName": MessageLookupByLibrary.simpleMessage("GoWind OA"),
    "appearance": MessageLookupByLibrary.simpleMessage("Appearance"),
    "backToHome": MessageLookupByLibrary.simpleMessage("Back to Home"),
    "bookmarkHint": MessageLookupByLibrary.simpleMessage(
      "Tap the bookmark button while reading to save",
    ),
    "bookmarkedCount": m0,
    "bookmarkedPostsLabel": MessageLookupByLibrary.simpleMessage("Bookmarked"),
    "bookmarks": MessageLookupByLibrary.simpleMessage("Bookmarks"),
    "browseCategories": MessageLookupByLibrary.simpleMessage(
      "Browse Categories",
    ),
    "browseHistory": MessageLookupByLibrary.simpleMessage("Browse History"),
    "cancel": MessageLookupByLibrary.simpleMessage("Cancel"),
    "changePasswordTitle": MessageLookupByLibrary.simpleMessage(
      "Change Password",
    ),
    "comments": MessageLookupByLibrary.simpleMessage("Comments"),
    "commentsCount": m1,
    "confirm": MessageLookupByLibrary.simpleMessage("Confirm"),
    "contactCommunity": MessageLookupByLibrary.simpleMessage("Community"),
    "contactCommunityDesc": MessageLookupByLibrary.simpleMessage(
      "Join our developer community on GitHub to report issues, share ideas, and contribute to the project.",
    ),
    "contactEmail": MessageLookupByLibrary.simpleMessage("Email"),
    "contactEmailDesc": MessageLookupByLibrary.simpleMessage(
      "You can reach us via email at support@gowind.dev for any questions, suggestions or feedback. We typically respond within 1-2 business days.",
    ),
    "contactUs": MessageLookupByLibrary.simpleMessage("Contact Us"),
    "contactWebsite": MessageLookupByLibrary.simpleMessage("Website"),
    "contactWebsiteDesc": MessageLookupByLibrary.simpleMessage(
      "Visit our official website gowind.dev for the latest updates, documentation, and community resources.",
    ),
    "dark": MessageLookupByLibrary.simpleMessage("Dark"),
    "darkMode": MessageLookupByLibrary.simpleMessage("Dark Mode"),
    "daysAgo": m2,
    "disclaimer": MessageLookupByLibrary.simpleMessage("Disclaimer"),
    "disclaimerContent1Desc": MessageLookupByLibrary.simpleMessage(
      "The information provided on this platform is for general informational purposes only. We make no warranties about the completeness, accuracy, or reliability of the content. Any action you take upon the information is strictly at your own risk.",
    ),
    "disclaimerContent1Title": MessageLookupByLibrary.simpleMessage(
      "Content Accuracy",
    ),
    "disclaimerContent2Desc": MessageLookupByLibrary.simpleMessage(
      "This platform may contain links to external websites. We have no control over the content and nature of these sites and are not responsible for any damages from browsing or using them.",
    ),
    "disclaimerContent2Title": MessageLookupByLibrary.simpleMessage(
      "External Links",
    ),
    "disclaimerContent3Desc": MessageLookupByLibrary.simpleMessage(
      "In no event shall we be liable for any direct, indirect, incidental, consequential, or special damages arising out of or in connection with the use of this platform.",
    ),
    "disclaimerContent3Title": MessageLookupByLibrary.simpleMessage(
      "Limitation of Liability",
    ),
    "discover": MessageLookupByLibrary.simpleMessage("Discover"),
    "errorOccurred": MessageLookupByLibrary.simpleMessage("Error Occurred!"),
    "featureNotAvailable": MessageLookupByLibrary.simpleMessage(
      "This feature is coming soon",
    ),
    "followSystem": MessageLookupByLibrary.simpleMessage("System"),
    "footerText": MessageLookupByLibrary.simpleMessage(
      "© 2026 GoWind OA  ·  Powered by Flutter",
    ),
    "genderFemale": MessageLookupByLibrary.simpleMessage("Female"),
    "genderMale": MessageLookupByLibrary.simpleMessage("Male"),
    "genderSecret": MessageLookupByLibrary.simpleMessage("Secret"),
    "guestUser": MessageLookupByLibrary.simpleMessage("Guest"),
    "home": MessageLookupByLibrary.simpleMessage("Home"),
    "hotSearch": MessageLookupByLibrary.simpleMessage("Hot Searches"),
    "hotTags": MessageLookupByLibrary.simpleMessage("Hot Tags"),
    "language": MessageLookupByLibrary.simpleMessage("Language"),
    "latestPosts": MessageLookupByLibrary.simpleMessage("Latest Posts"),
    "light": MessageLookupByLibrary.simpleMessage("Light"),
    "likes": MessageLookupByLibrary.simpleMessage("Likes"),
    "login": MessageLookupByLibrary.simpleMessage("Login"),
    "loginButton": MessageLookupByLibrary.simpleMessage("Login"),
    "tenantCode": MessageLookupByLibrary.simpleMessage("Tenant Code"),
    "tenantCodeHint": MessageLookupByLibrary.simpleMessage("Leave empty for platform login"),
    "loginFailed": MessageLookupByLibrary.simpleMessage(
      "Login failed, please check username and password",
    ),
    "loginForMore": MessageLookupByLibrary.simpleMessage(
      "Login for more features",
    ),
    "loginSuccess": MessageLookupByLibrary.simpleMessage("Login successful"),
    "logout": MessageLookupByLibrary.simpleMessage("Logout"),
    "logoutConfirm": MessageLookupByLibrary.simpleMessage(
      "Are you sure you want to logout?",
    ),
    "manageComments": MessageLookupByLibrary.simpleMessage(
      "Manage your comments",
    ),
    "me": MessageLookupByLibrary.simpleMessage("Me"),
    "monthDay": m3,
    "myBookmarks": MessageLookupByLibrary.simpleMessage("My Bookmarks"),
    "myComments": MessageLookupByLibrary.simpleMessage("My Comments"),
    "noBookmarks": MessageLookupByLibrary.simpleMessage(
      "No bookmarked articles yet",
    ),
    "noCommentsYet": MessageLookupByLibrary.simpleMessage("No comments yet"),
    "noNewMessages": MessageLookupByLibrary.simpleMessage("No new messages"),
    "noRelatedPosts": MessageLookupByLibrary.simpleMessage(
      "No related articles yet",
    ),
    "noSearchResults": m4,
    "notifications": MessageLookupByLibrary.simpleMessage("Notifications"),
    "oaAttendanceCheckIn": MessageLookupByLibrary.simpleMessage("Check In"),
    "oaAttendanceDayResultAbsent": MessageLookupByLibrary.simpleMessage(
      "Absent",
    ),
    "oaAttendanceDayResultEarlyLeave": MessageLookupByLibrary.simpleMessage(
      "Early Leave",
    ),
    "oaAttendanceDayResultLate": MessageLookupByLibrary.simpleMessage("Late"),
    "oaAttendanceDayResultNormal": MessageLookupByLibrary.simpleMessage(
      "Normal",
    ),
    "oaAttendanceDayResultOnLeave": MessageLookupByLibrary.simpleMessage(
      "On Leave",
    ),
    "oaAttendanceDayResultPending": MessageLookupByLibrary.simpleMessage(
      "Pending",
    ),
    "oaAttendanceHint": MessageLookupByLibrary.simpleMessage(
      "Check-in verifies your location and Wi-Fi against the company fence whitelist.",
    ),
    "oaAttendanceLocating": MessageLookupByLibrary.simpleMessage("Locating…"),
    "oaAttendanceLocationUnavailable": MessageLookupByLibrary.simpleMessage(
      "Unable to obtain current location. Please retry.",
    ),
    "oaAttendancePermissionDenied": MessageLookupByLibrary.simpleMessage(
      "Location permission denied. Check-in requires location access.",
    ),
    "oaAttendanceResultDenied": MessageLookupByLibrary.simpleMessage(
      "Check-in denied: not in company fence nor Wi-Fi whitelist.",
    ),
    "oaAttendanceResultInFence": MessageLookupByLibrary.simpleMessage(
      "Checked in: inside company geofence.",
    ),
    "oaAttendanceResultInWifi": MessageLookupByLibrary.simpleMessage(
      "Checked in: matched company Wi-Fi whitelist.",
    ),
    "oaAttendanceSubmitting": MessageLookupByLibrary.simpleMessage(
      "Submitting…",
    ),
    "oaAttendanceTitle": MessageLookupByLibrary.simpleMessage("Attendance"),
    "oaCompensationTypeCompLeave": MessageLookupByLibrary.simpleMessage(
      "Compensatory Leave",
    ),
    "oaCompensationTypeOvertimePay": MessageLookupByLibrary.simpleMessage(
      "Overtime Pay",
    ),
    "oaHalfOfDayAm": MessageLookupByLibrary.simpleMessage("AM"),
    "oaHalfOfDayPm": MessageLookupByLibrary.simpleMessage("PM"),
    "oaInstanceStatusApproved": MessageLookupByLibrary.simpleMessage(
      "Approved",
    ),
    "oaInstanceStatusPending": MessageLookupByLibrary.simpleMessage(
      "In Progress",
    ),
    "oaInstanceStatusRejected": MessageLookupByLibrary.simpleMessage(
      "Rejected",
    ),
    "oaInstanceStatusWithdrawn": MessageLookupByLibrary.simpleMessage(
      "Withdrawn",
    ),
    "oaLogActionApprove": MessageLookupByLibrary.simpleMessage("Approved"),
    "oaLogActionForward": MessageLookupByLibrary.simpleMessage("Forwarded"),
    "oaLogActionReject": MessageLookupByLibrary.simpleMessage("Rejected"),
    "oaLogActionSubmit": MessageLookupByLibrary.simpleMessage("Submitted"),
    "oaLogActionWithdraw": MessageLookupByLibrary.simpleMessage("Withdrawn"),
    "oaNotificationsEmpty": MessageLookupByLibrary.simpleMessage(
      "No internal message notifications.",
    ),
    "oaNotificationsNotConfigured": MessageLookupByLibrary.simpleMessage(
      "Push channel not configured. See docs/oa-mobile-design.md.",
    ),
    "oaNotificationsTitle": MessageLookupByLibrary.simpleMessage(
      "Notifications",
    ),
    "oaSealTypeContractSeal": MessageLookupByLibrary.simpleMessage(
      "Contract Seal",
    ),
    "oaSealTypeFinanceSeal": MessageLookupByLibrary.simpleMessage(
      "Finance Seal",
    ),
    "oaSealTypeLegalSeal": MessageLookupByLibrary.simpleMessage(
      "Legal Representative Seal",
    ),
    "oaSealTypeOfficialSeal": MessageLookupByLibrary.simpleMessage(
      "Official Seal",
    ),
    "oaSubmitApplyDefinitionCode": MessageLookupByLibrary.simpleMessage(
      "Definition Code",
    ),
    "oaSubmitApplyDefinitionVersion": MessageLookupByLibrary.simpleMessage(
      "Definition Version",
    ),
    "oaSubmitApplyFormData": MessageLookupByLibrary.simpleMessage(
      "Form Data (JSON)",
    ),
    "oaSubmitApplySubmit": MessageLookupByLibrary.simpleMessage("Submit"),
    "oaSubmitApplyTitle": MessageLookupByLibrary.simpleMessage(
      "New Workflow Apply",
    ),
    "oaSubmitApplyTitleField": MessageLookupByLibrary.simpleMessage("Title"),
    "oaTabAttendance": MessageLookupByLibrary.simpleMessage("Attendance"),
    "oaTabNotifications": MessageLookupByLibrary.simpleMessage("Notifications"),
    "oaTabWorkflow": MessageLookupByLibrary.simpleMessage("Workflow"),
    "oaTaskDetailApprove": MessageLookupByLibrary.simpleMessage("Approve"),
    "oaTaskDetailCancel": MessageLookupByLibrary.simpleMessage("Cancel"),
    "oaTaskDetailComment": MessageLookupByLibrary.simpleMessage("Comment"),
    "oaTaskDetailConfirm": MessageLookupByLibrary.simpleMessage("Confirm"),
    "oaTaskDetailFormDataTitle": MessageLookupByLibrary.simpleMessage(
      "Form Data",
    ),
    "oaTaskDetailForward": MessageLookupByLibrary.simpleMessage("Forward"),
    "oaTaskDetailAddSign": MessageLookupByLibrary.simpleMessage("Add Approver"),
    "oaTaskDetailReturn": MessageLookupByLibrary.simpleMessage("Return & Rerun"),
    "oaTaskDetailNoReturnableNode":
        MessageLookupByLibrary.simpleMessage("No upstream node to return to"),
    "oaTaskDetailReturnDone":
        MessageLookupByLibrary.simpleMessage("Returned; the flow reruns from the selected node"),
    "oaTaskRemind": MessageLookupByLibrary.simpleMessage("Remind"),
    "oaTaskRemindDone": MessageLookupByLibrary.simpleMessage("Reminder sent to the current approver"),
    "oaTaskDetailForwardDialogTitle": MessageLookupByLibrary.simpleMessage(
      "Forward Task",
    ),
    "oaTaskDetailForwardTo": MessageLookupByLibrary.simpleMessage(
      "Forward To User ID",
    ),
    "oaTaskDetailHistoryEmpty": MessageLookupByLibrary.simpleMessage(
      "No approval history.",
    ),
    "oaTaskDetailHistoryTitle": MessageLookupByLibrary.simpleMessage(
      "Approval History",
    ),
    "oaTaskDetailLoading": MessageLookupByLibrary.simpleMessage("Loading..."),
    "oaTaskDetailReject": MessageLookupByLibrary.simpleMessage("Reject"),
    "oaTaskDetailSummaryTitle": MessageLookupByLibrary.simpleMessage(
      "Application Summary",
    ),
    "oaTaskDetailSummaryTitleField": MessageLookupByLibrary.simpleMessage(
      "Title",
    ),
    "oaTaskDetailTitle": MessageLookupByLibrary.simpleMessage("Task Detail"),
    "oaTaskListEmpty": MessageLookupByLibrary.simpleMessage("No items"),
    "oaTaskListFabApply": MessageLookupByLibrary.simpleMessage("New Apply"),
    "oaTaskListOccurredAt": MessageLookupByLibrary.simpleMessage("Occurred At"),
    "oaTaskListStatus": MessageLookupByLibrary.simpleMessage("Status"),
    "oaTaskListTitlePending": MessageLookupByLibrary.simpleMessage(
      "Tasks Awaiting My Approval",
    ),
    "oaTaskListTitleSubmitted": MessageLookupByLibrary.simpleMessage(
      "My Submissions",
    ),
    "oaTaskStatusApproved": MessageLookupByLibrary.simpleMessage("Approved"),
    "oaTaskStatusCancelled": MessageLookupByLibrary.simpleMessage("Cancelled"),
    "oaTaskStatusPending": MessageLookupByLibrary.simpleMessage("In Progress"),
    "oaTaskStatusRejected": MessageLookupByLibrary.simpleMessage("Rejected"),
    "pageNotFound": MessageLookupByLibrary.simpleMessage("Page Not Found"),
    "pageNotFoundDesc": MessageLookupByLibrary.simpleMessage(
      "Sorry, the page you are looking for does not exist or has been moved.",
    ),
    "password": MessageLookupByLibrary.simpleMessage("Password"),
    "passwordHint": MessageLookupByLibrary.simpleMessage("Enter password"),
    "postsCount": m5,
    "postsCountFull": m6,
    "privacyContent1Desc": MessageLookupByLibrary.simpleMessage(
      "We collect minimal personal information necessary to provide our services. This may include your email address, username, and usage preferences. We do not sell or share your personal data with third parties.",
    ),
    "privacyContent1Title": MessageLookupByLibrary.simpleMessage(
      "Information Collection",
    ),
    "privacyContent2Desc": MessageLookupByLibrary.simpleMessage(
      "Your data is stored securely on our servers with industry-standard encryption. We retain your data only for as long as necessary to provide the services or as required by law.",
    ),
    "privacyContent2Title": MessageLookupByLibrary.simpleMessage(
      "Data Storage",
    ),
    "privacyContent3Desc": MessageLookupByLibrary.simpleMessage(
      "We use essential cookies to ensure the proper functioning of the platform. Analytics cookies may be used to improve user experience, which can be disabled in your browser settings.",
    ),
    "privacyContent3Title": MessageLookupByLibrary.simpleMessage(
      "Cookies & Tracking",
    ),
    "privacyContent4Desc": MessageLookupByLibrary.simpleMessage(
      "You have the right to access, correct, or delete your personal data at any time. Contact our support team for any privacy-related requests.",
    ),
    "privacyContent4Title": MessageLookupByLibrary.simpleMessage("Your Rights"),
    "privacyPolicy": MessageLookupByLibrary.simpleMessage("Privacy Policy"),
    "profileAccountInfo": MessageLookupByLibrary.simpleMessage("Account Info"),
    "profileAvatar": MessageLookupByLibrary.simpleMessage("Avatar"),
    "profileChangePassword": MessageLookupByLibrary.simpleMessage(
      "Change Password",
    ),
    "profileConfirmPassword": MessageLookupByLibrary.simpleMessage(
      "Confirm New Password",
    ),
    "profileCreatedAt": MessageLookupByLibrary.simpleMessage("Registered"),
    "profileEditableInfo": MessageLookupByLibrary.simpleMessage(
      "Editable Info",
    ),
    "profileEmail": MessageLookupByLibrary.simpleMessage("Email"),
    "profileGender": MessageLookupByLibrary.simpleMessage("Gender"),
    "profileLastLogin": MessageLookupByLibrary.simpleMessage("Last Login"),
    "profileLoadFailed": MessageLookupByLibrary.simpleMessage("Load failed"),
    "profileMobile": MessageLookupByLibrary.simpleMessage("Mobile"),
    "profileNewPassword": MessageLookupByLibrary.simpleMessage("New Password"),
    "profileNickname": MessageLookupByLibrary.simpleMessage("Nickname"),
    "profileOldPassword": MessageLookupByLibrary.simpleMessage("Old Password"),
    "profileOrgUnit": MessageLookupByLibrary.simpleMessage("Department"),
    "profilePasswordChangeFailed": MessageLookupByLibrary.simpleMessage(
      "Password change failed",
    ),
    "profilePasswordChanged": MessageLookupByLibrary.simpleMessage(
      "Password changed",
    ),
    "profilePasswordMismatch": MessageLookupByLibrary.simpleMessage(
      "The new passwords do not match",
    ),
    "profilePasswordTooShort": MessageLookupByLibrary.simpleMessage(
      "New password must be at least 6 characters",
    ),
    "profilePosition": MessageLookupByLibrary.simpleMessage("Position"),
    "profileRealname": MessageLookupByLibrary.simpleMessage("Real Name"),
    "profileRemark": MessageLookupByLibrary.simpleMessage("Remark"),
    "profileRoles": MessageLookupByLibrary.simpleMessage("Roles"),
    "profileSave": MessageLookupByLibrary.simpleMessage("Save"),
    "profileSaveFailed": MessageLookupByLibrary.simpleMessage("Save failed"),
    "profileSaveNothing": MessageLookupByLibrary.simpleMessage(
      "Nothing to save",
    ),
    "profileSaveSuccess": MessageLookupByLibrary.simpleMessage("Saved"),
    "profileTenant": MessageLookupByLibrary.simpleMessage("Tenant"),
    "profileTitle": MessageLookupByLibrary.simpleMessage("Personal Info"),
    "profileUsername": MessageLookupByLibrary.simpleMessage("Username"),
    "readPosts": MessageLookupByLibrary.simpleMessage("Articles Read"),
    "readingStats": MessageLookupByLibrary.simpleMessage("Reading Stats"),
    "readingTime": MessageLookupByLibrary.simpleMessage("Reading Time"),
    "recommend": MessageLookupByLibrary.simpleMessage("Recommend"),
    "recommendedReading": MessageLookupByLibrary.simpleMessage(
      "Recommended Reading",
    ),
    "relatedArticles": MessageLookupByLibrary.simpleMessage("Related Articles"),
    "relatedPostsCount": m7,
    "relatedPostsCountFull": m8,
    "relatedTags": MessageLookupByLibrary.simpleMessage("Related Tags"),
    "reply": MessageLookupByLibrary.simpleMessage("Reply"),
    "search": MessageLookupByLibrary.simpleMessage("Search"),
    "searchHint": MessageLookupByLibrary.simpleMessage(
      "Search articles, tags...",
    ),
    "settings": MessageLookupByLibrary.simpleMessage("Settings"),
    "share": MessageLookupByLibrary.simpleMessage("Share"),
    "termsContent1Desc": MessageLookupByLibrary.simpleMessage(
      "By accessing and using this platform, you agree to be bound by these Terms of Service. If you do not agree with any part of these terms, you must not use the platform.",
    ),
    "termsContent1Title": MessageLookupByLibrary.simpleMessage(
      "Acceptance of Terms",
    ),
    "termsContent2Desc": MessageLookupByLibrary.simpleMessage(
      "You are responsible for maintaining the confidentiality of your account. You agree not to post any content that is unlawful, harmful, threatening, abusive, or otherwise objectionable.",
    ),
    "termsContent2Title": MessageLookupByLibrary.simpleMessage(
      "User Responsibilities",
    ),
    "termsContent3Desc": MessageLookupByLibrary.simpleMessage(
      "Users must not attempt to gain unauthorized access to our systems, interfere with the platform\'s operation, or use automated tools to scrape or collect data without permission.",
    ),
    "termsContent3Title": MessageLookupByLibrary.simpleMessage(
      "Prohibited Activities",
    ),
    "termsContent4Desc": MessageLookupByLibrary.simpleMessage(
      "We reserve the right to modify these terms at any time. Continued use of the platform after changes constitutes acceptance of the updated terms.",
    ),
    "termsContent4Title": MessageLookupByLibrary.simpleMessage("Modifications"),
    "termsOfService": MessageLookupByLibrary.simpleMessage("Terms of Service"),
    "themeColor": MessageLookupByLibrary.simpleMessage("Theme Color"),
    "themeLanguagePrefs": MessageLookupByLibrary.simpleMessage(
      "Theme, language & preferences",
    ),
    "today": MessageLookupByLibrary.simpleMessage("Today"),
    "username": MessageLookupByLibrary.simpleMessage("Username"),
    "usernameHint": MessageLookupByLibrary.simpleMessage("Enter username"),
    "versionInfo": MessageLookupByLibrary.simpleMessage("Version info & help"),
    "viewReadingHistory": MessageLookupByLibrary.simpleMessage(
      "View reading history",
    ),
    "views": MessageLookupByLibrary.simpleMessage("Views"),
    "weeksAgo": m9,
    "welcomeBack": MessageLookupByLibrary.simpleMessage("Welcome back"),
    "writeComment": MessageLookupByLibrary.simpleMessage(
      "Write your comment...",
    ),
    "yearMonthDay": m10,
    "yesterday": MessageLookupByLibrary.simpleMessage("Yesterday"),
  };
}
