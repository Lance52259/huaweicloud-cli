# Meeting (Meeting) Error Codes

This file is the model error code table for all operations of the service Meeting. The "Common Error Codes" section of each operation document references this file.

| Error Code | HTTP Status | Description | Solution |
| --- | --- | --- | --- |
| USG.000000001 |  | Server busy. | Please try again later. |
| USG.000000003 |  | Incorrect request parameters. | Please check whether the parameter is correct. |
| USG.201000000 |  | Invalid token. | Please check the value of the request header field x-auth-token or x-access-token. |
| USG.201000001 |  | Failed to connect to eSight. Check whether the interconnection parameters are correctly set and whether the eSight server is working properly. | Please submit the service ticket. |
| USG.201000002 |  | Failed to connect to the eSight redirection server. Check whether the interconnection parameters are correctly set and whether the eSight redirection server is working properly. | Please submit the service ticket. |
| USG.201000003 |  | Failed to connect to the SMS and email server. Check whether the interconnection parameters are correctly set. | Please submit the service ticket. |
| USG.201000006 |  | The country code of the mobile number is incorrect. | Please enter the correct country code for the mobile phone number. |
| USG.201000007 |  | The email address cannot be empty. | Please fill in the correct user email address. |
| USG.201000008 |  | The email address and mobile number cannot be both empty. | Please enter at least one email address and mobile number. |
| USG.201000009 |  | Failed to connect to the ECS. Check whether the interconnection parameters are correctly set and whether the ECS is working properly. | Please submit the service ticket. |
| USG.201000010 |  | Failed to connect to the Clouddrive. Check the interconnection settings. | Please submit the service ticket. |
| USG.201000011 |  | Failed to connect to the Nginx. Check the interconnection settings. | Please submit the service ticket. |
| USG.201000012 |  | Only some query operations are supported at the standby site. | The standby site only supports some query operations. Do not perform other operations. |
| USG.201000013 |  | The OBS service is unavailable. | Please submit the service ticket. |
| USG.201000019 |  | Failed to connect to the PushCenter. Check whether the interconnection parameters are correctly set and whether the PushCenter is working properly. | Please submit the service ticket. |
| USG.201000020 |  | Failed to connect to the PushCenter. Check the parameter settings. | Please check whether the push gateway address is correct. |
| USG.201000021 |  | Updating SP or enterprise resources... Try again later. | Please wait 5 minutes and try again. |
| USG.201000039 |  | The text content contains sensitive words. | The text contains sensitive words, please modify the text. |
| USG.201010000 |  | The SP does not exist. | Please confirm whether the request parameters are correct |
| USG.201010001 |  | The SP name already exists. | Please replace other SP names to avoid conflicts with other SP names in the system. |
| USG.201010002 |  | The SP domain name already exists. | Please replace other SP names to avoid conflicts with other SP names in the system. |
| USG.201010003 |  | The tenant ID already exists. | Please change other tenant ID and try again. |
| USG.201010004 |  | The SP has enterprises and cannot be deleted. | Please delete the enterprise under the SP and try again. |
| USG.201010005 |  | The maximum number of enterprises cannot be less than the number of enterprises created under the SP. | Ensure that the maximum number of sub enterprises must not be less than the number of enterprises that the SP has created. |
| USG.201010007 |  | The number of SP resources cannot be less than the total number of resources of enterprises managed under the SP. | Please ensure that the number of SP resources cannot be less than the total number of resources of the hosting enterprise. |
| USG.201020000 |  | The enterprise does not exist. | Please confirm whether the request parameters are correct. |
| USG.201020001 |  | The enterprise name already exists. | Please use other enterprise names to avoid conflicts with other enterprise names in the system. |
| USG.201020002 |  | The enterprise domain name already exists. | Please use other enterprise domain name to avoid conflicts with other enterprise domain name in the system. |
| USG.201020003 |  | The tenant ID already exists. | Please change other tenant ID and try again. |
| USG.201020004 |  | The total number of meeting resources allocated to the enterprise exceeds the number of meeting resources that you have purchased. Check the number of meeting resources allocated to the enterprise. | Please check the number of conference resources allocated to this enterprise. |
| USG.201020005 |  | The SP does not have the PSTN call permissions and cannot configure the permissions for its enterprises. | SP has no outbound call permission, which cannot be configured for its subordinate enterprises. |
| USG.201020006 |  | The number of enterprises that you can create has reached the maximum. If necessary, go to the Huawei Cloud Meeting website to purchase more resources. | Please go to Huawei cloud conference official website to purchase more resources and try again. |
| USG.201020007 |  | The enterprise has users or terminals and cannot be deleted. | Please go to Huawei cloud conference official website to purchase more resources and try again. |
| USG.201020008 |  | The number of enterprises exceeds the maximum. | The number of enterprises should not exceed the system limit. |
| USG.201020011 |  | The number of sensitive words exceeds the maximum. | Please do not exceed the maximum number of sensitive words. |
| USG.201030002 |  | Adding the department timed out. Try again later. | Service internal error, please try again later. |
| USG.201040002 |  | The user‘s email address and mobile number cannot be both empty. | Please try again later. |
| USG.201040009 |  | The user does not exist. | Please confirm whether the user account is correct. |
| USG.201040014 |  | The user cannot be deleted. | This user cannot be deleted, please do not delete this user. |
| USG.201040015 |  | The email address cannot be empty. | Please fill in the correct user email address. |
| USG.201040016 |  | Week password. Set another password. | Please set a more secure password as required. |
| USG.201040019 |  | The number of users registered free of charge has reached the upper limit. | Please purchase commercial enterprise resources and try again. |
| USG.201040020 |  | The email address or mobile number already exists. | Please change another email or mobile number. |
| USG.201040021 |  | The third-party account already exists. | Please change other third-party accounts. |
| USG.201040025 |  | The country code of the mobile number is incorrect. | Please enter the correct country code for the mobile phone number. |
| USG.201050003 |  | The administrator's mobile number and email address of the device that supports the activation code cannot be empty at the same time. | Please ensure that the mobile number and email address of the administrator cannot be empty. |
| USG.201050007 |  | The terminal type is currently unsupported. Check the system configuration. | Please check whether the terminal type is correct. |
| USG.201050008 |  | The device model does not support projection codes. | Please replace the device model that supports projection code and try again. |
| USG.201050009 |  | The projection code generation mode must be configured for devices of this model. | Please configure projection code generation mode for this device model and try again. |
| USG.201060000 |  | The meeting access number does not exist. | Please check whether the input meeting access number is correct |
| USG.201060001 |  | The meeting type does not match the authentication type. | Please confirm whether the request parameters are correct. |
| USG.201060002 |  | The meeting access number already exists. Check and try again. | Please confirm whether the request parameters are correct. |
| USG.201060003 |  | The meeting access number cannot be a prefix. For example, if the access number +86571 exists, the new access number cannot be +8657 or +865711. | Please do not use meeting access number as prefix. |
| USG.201060004 |  | The meeting access number already exists. | Please replace other meeting access number. |
| USG.201060005 |  | The meeting access number does not belong to the SP. | Please confirm whether the request parameters are correct. |
| USG.201060006 |  | The meeting access number has been allocated to an enterprise of the SP and cannot be recycled. | Please submit the service ticket. |
| USG.201060007 |  | Deletion failed. The meeting access number has been allocated to the SP. Recycle the meeting access number before deleting it. | The meeting access number has been assigned to the SP, please recycle it before deleting it. |
| USG.201060008 |  | Modification failed. An existing meeting access number uses the number prefix. | Please delete the meeting access number prefixed with this number and try again. |
| USG.201060009 |  | The meeting access number does not match the prefix. | Please confirm whether the request parameters are correct. |
| USG.201070000 |  | The number pool does not exist. | Please confirm whether the request parameters are correct. |
| USG.201070001 |  | The length of the start number is different from that of the end number, or the start number is greater than the end number. | Please ensure that the starting number and ending number are consistent in length. |
| USG.201070002 |  | Some numbers in the new number segment are the same as those in the existing number segment. Check the number segment. | Check the number segment is correct. |
| USG.201070003 |  | The number segment has been used by an enterprise and cannot be modified or deleted. | Please use another segment. |
| USG.201070004 |  | No idle numbers available in the system. Try again later. | The system has no idle number, please try again later. |
| USG.201070010 |  | Modification failed. An existing number segment uses the number prefix. | Please delete the number field using this number prefix or select another number prefix that is not used. |
| USG.201070011 |  | The start number or end number does not match the number prefix or is the same as the number prefix. | Make sure that the start or end number matches the number prefix and cannot be the same as the number prefix. |
| USG.201080007 |  | The length of the start ID is different from that of the end ID, or the start ID is greater than the end ID. | Please ensure that the start and end ID lengths are consistent and that the start ID cannot be greater than the end ID. |
| USG.201080008 |  | The cloud meeting room ID segment already exists. | Please replace the cloud conference room ID segment and try again. |
| USG.201080009 |  | The cloud meeting room ID segment has been allocated and cannot be modified or deleted. | Please recycle the cloud meeting room ID segment and try again |
| USG.201080010 |  | No idle cloud meeting room ID. | The system has no available cloud meeting room ID, please try again later. |
| USG.201080011 |  | Before initializing the cloud meeting room ID or personal meeting ID, ensure that ID segments are robust in the system. | Please check whether the system ID segment is sufficient. |
| USG.201080014 |  | No cloud meeting rooms available. | No cloud meeting room available, please try again later. |
| USG.201090001 |  | The cloud meeting room package name already exists. | Please change the name of other private cloud Conference Room Package. |
| USG.201090002 |  | A conflict occurred when allocating the cloud meeting room package. | Please submit the service ticket. |
| USG.201090003 |  | The name of a cloud meeting room package cannot be changed after the package is allocated. | Please recycle the cloud meeting room package and try again. |
| USG.201090004 |  | No cloud meeting room package is allocated to the SP. | Please assign the cloud meeting room package to the SP and try again. |
| USG.201090005 |  | The number of cloud meeting room packages that can be allocated reaches the upper limit. Check the purchased cloud meeting room packages. | Please check the purchased cloud conference room package resources. |
| USG.201090006 |  | The number of cloud meeting room packages allocated by the system administrator to the SP is less than that allocated by the SP to its enterprises. | Please ensure that the number of private cloud conference room packages assigned by the system administrator to the SP is not less than the number assigned by the SP to the enterprise. |
| USG.201090007 |  | The cloud meeting room package has been allocated to an enterprise and cannot be reclaimed by the SP. | Please recycle the cloud meeting room resources first and then try again. |
| USG.201090008 |  | The number of cloud meeting room packages allocated by the SP administrator to enterprises cannot be less than the number of cloud meeting room packages that the enterprises have allocated to users. | Please ensure that the number of private cloud conference room packages assigned by the SP administrator to the enterprise cannot be less than the number assigned by the enterprise to users |
| USG.201090010 |  | The cloud meeting room package has been allocated to the SP and cannot be deleted. | Please recycle the package assigned to the SP and try again. |
| USG.201090011 |  | Up to 1000 cloud meeting rooms can be allocated to an enterprise at a time. | The number of cloud meetings allocated to the enterprise each time should not exceed 1000. |
| USG.201090012 |  | No cloud meeting room package is allocated to the enterprise. | Please assign the cloud conference room package to the enterprise and try again. |
| USG.201100000 |  | The file size exceeds the limit. | The file size exceeds the limit. Please check the file size. |
| USG.201100001 |  | The file size exceeds the limit. | The file size exceeds the limit. Please check the file size. |
| USG.201100002 |  | The file format is incorrect. | Please check whether the file format meets the requirements. |
| USG.201100003 |  | The file is empty. | Please confirm whether the file content is empty. |
| USG.201100004 |  | The file is empty or the file format does not meet the requirements. | Please check whether the file content is empty or whether the file format meets the requirements. |
| USG.201100005 |  | The number of rows in the file exceeds the maximum allowed limit. | Please do not exceed the limit. |
| USG.201100006 |  | A task of the same type is running. Try again later. | Tasks of the same type are running, please try again later. |
| USG.201100007 |  | The record cannot be deleted because the task is not complete. | Please try to delete after the task ends. |
| USG.201100008 |  | The table cannot be verified. | Please submit the service ticket. |
| USG.201100010 |  | Import failed. The user already exists. | Please confirm whether the user already exists. |
| USG.201100012 |  | The imported file does not match the template provided by the system. Download and use the latest template. | Please download the latest template and try again. |
| USG.201110000 |  | The group does not exist. | Please confirm whether the request parameters are correct. |
| USG.201110001 |  | The same-level group name exists. | The same-level group name already exists. Please change the group name and try again. |
| USG.201110002 |  | The group level exceeds the maximum allowed limit. | Please change the group name and try again. |
| USG.201110003 |  | The number of groups at each level exceeds the maximum allowed limit. | Do not exceed the maximum number of groups per level. |
| USG.201110004 |  | The parent group cannot be itself or its subgroup. | Please ensure that the parent group cannot be itself or its child group. |
| USG.201110005 |  | The group has an enterprise and cannot be deleted. | Please delete the enterprise under this group and try again. |
| USG.201110006 |  | The root group cannot be deleted. | Do not delete the system default root group. |
| USG.201120000 |  | The enterprise resource ID does not exist. | Please confirm whether the request parameters are correct. |
| USG.201120001 |  | SP resources are insufficient and cannot be allocated to enterprises. | Please submit the service ticket. |
| USG.201120002 |  | The resources of the same ID exist in an enterprise. | Please submit the service ticket. |
| USG.201120003 |  | The resource expiration date must be later than the current date. | The expiration time of the resource should be greater than the current time. |
| USG.201120004 |  | Resource operations cannot be edited. | Resource is being operated, please do not edit. |
| USG.201130000 |  | Failed to download the file. | Please submit the service ticket. |
| USG.201130001 |  | No privacy statement is selected. | Please select the privacy statement to upload. |
| USG.201130002 |  | Failed to upload the privacy statement. | Failed to upload the privacy statement. Please try again later. |
| USG.201130003 |  | The input parameter for uploading the privacy statement is incorrect. | Please confirm to upload the privacy statement input parameters. |
| USG.201130004 |  | The input parameter for downloading the privacy statement is incorrect. | Please confirm whether the download input parameters are correct. |
| USG.201130005 |  | The file to download does not exist. | Please confirm whether the request parameters are correct. |
| USG.201130006 |  | The file to download does not exist. | Please confirm whether the request parameters are correct. |
| USG.201130007 |  | The file size cannot exceed 2 MB. | The size of the uploaded file should not exceed 2M. |
| USG.201130008 |  | The file format must be .docx. | Please use file type .docx files |
| USG.201200001 |  | The application name already exists. | This application name already exists. Please change another application name. |
| USG.201200002 |  | The application name is empty. | Please confirm whether the application name in the request parameter is empty. |
| USG.201200003 |  | The application does not exist. | Please confirm whether the request parameters are correct. |
| USG.201200004 |  | The plug-in does not exist. | Please confirm whether the request parameters are correct. |
| USG.201200005 |  | Associated apps exist. Delete them first. | Please delete the associated app and try again. |
| USG.201200006 |  | The plug-in already exists. | The plug-in application already exists, please replace other plug-ins. |
| USG.201200007 |  | The plug-in name already exists. | The plug-in application name already exists. Please change another plug-in application name. |
| USG.202010007 |  | The data already exists. | Data already exists, please use other data. |
| USG.202040001 |  | The user does not exist in the enterprise. | The specified user ID is not in the enterprise. Ensure that the user is in the enterprise. |
| USG.202040002 |  | Unsupported image type. | Upload an image in a supported format. |
| USG.202040003 |  | Invalid image size. | Please adjust the size of the image to the proper size. The maximum size of the image is 4096 x 4096. |
| USG.202040004 |  | Unresolvable image. | Please upload the correct image file. |
| USG.202040005 |  | The image file is too large. | The image file is too large. The maximum size of the image file is 10 MB. |
| USG.206010028 |  | Use SSO for login. | The enterprise has enabled SSO login, please use SSO login. |
| USG.206030006 |  | Incorrect old password. | Please confirm whether the old password entered is correct. |
| USG.206030007 |  | The length of the new password does not meet the requirements. | Please meet the length requirements when setting a new password. |
| USG.206030008 |  | The password complexity does not meet the requirements. | Please meet the complexity requirements when setting the password. |
| USG.206030009 |  | The new password must be different from any of the previous old passwords. | Please do not set the same password as the old password. |
| USG.206030010 |  | The password cannot contain three or more of the same characters consecutively. | Please do not include more than 3 repeated characters when setting the password |
| USG.206030011 |  | The password cannot be changed within five minutes upon the last password change. | Please wait 5 minutes at least before attempting to change your password. |
| USG.206030012 |  | The password cannot be the account or the account spelled backwards. | Please do not include the account or its reverse order account when setting the password. |
| USG.206030013 |  | At least two characters must be different between the new and old passwords. | Please set at least two characters different from the old password in the new password. |
| USG.206030014 |  | Invalid password format. | Please set the password according to the relevant format requirements. |
| USG.000000004 |  | Invalid request. | Please check the value of the request header field x-auth-token or x-access-token. |
| USG.206010000 |  | The name or password is incorrect. | Please check whether the user name or password entered is correct. |
| USG.206010005 |  | Login timed out. Log in again. | Login has timed out, please login again. |
| USG.206010011 |  | The verification code cannot be empty. | The verification code cannot be empty. Please enter the verification code. |
| USG.206010013 |  | The redirection failed. | Please submit the service ticket. |
| USG.206010022 |  | SSO failed. | Please submit the service ticket. |
| USG.206020000 |  | Invalid authentication information. | Please check the value of the request header field x-auth-token or x-access-token. |
| USG.206030017 |  | Access denied. | Please check the value of the request header field x-auth-token or x-access-token. |
| USG.206010008 |  | The user does not exist or is not activated and cannot be used for login. | Please confirm whether the user information exists and is activated and try again. |
| USG.206010012 |  | Incorrect verification code. | Verification of verification code failed. Please enter the correct verification code. |
| USG.206010023 |  | The current enterprise domain name or account does not support SSO. | Please log in using other methods or check whether the enterprise domain name is correct. |
| USG.206030000 |  | The user does not exist. | Please confirm whether the request parameters are correct. |
| USG.206030001 |  | The verification code is incorrect or has expired. Obtain a new one. | The verification code is incorrect or invalid. Please obtain the verification code again. |
| USG.206030002 |  | Incorrect verification code. | The verification code is incorrect. Please enter the correct verification code. |
| USG.206030004 |  | Resend the verification code 180 seconds later. | Please resend the verification code in 180 seconds. |
| USG.206030005 |  | The system does not support password change. | The system does not support password modification, please do not modify the password. |
| USG.206030016 |  | You do not have the permissions to reset the password. | Please use a user with reset password permission to reset the password. |
| USG.206030018 |  | The number of password retrieval times in a day has reached the maximum (10). | Please wait 24 hours before trying to retrieve your password. |
| USG.206030019 |  | The number of incorrect verification code inputs exceeds the maximum. Obtain a new verification code. | The number of errors in the verification code exceeds the maximum. Please obtain the verification code again. |
| USG.206030024 |  | Failed to send the SMS message because the enterprise does not have the permissions to send SMS messages. | Please send SMS notification after applying for commercial enterprise. |
| USG.206030027 |  | The number of password reset times in a day has reached the maximum (5). | Please try to reset the password again after 24 hours. |
| USG.206030028 |  | The SSO login function has been enabled and the password cannot be changed. | System shutdown SSO login and retry. |
| USG.206010007 |  | The account is not activated and cannot be used for login. | Please activate your account before logging in. |
| USG.206030015 |  | The user has been locked. Try again later. | The user is locked. Please try again later. |
| USG.000000002 |  | Server busy. | Please submit the service ticket. |
| USG.000000010 |  | Server busy. | Please submit the service ticket. |
| USG.206010010 |  | Failed to obtain the verification code. | Please submit the service ticket. |
| USG.206030003 |  | Failed to send the verification code. | Please submit the service ticket. |
| USG.206030020 |  | Failed to send the SMS message. | Please submit the service ticket. |
| USG.206030021 |  | Failed to send the email. | Please submit the service ticket. |
| USG.206030022 |  | Failed to send the reset password. | Please submit the service ticket. |
| USG.206030023 |  | Failed to send the verification code. | Please submit the service ticket. |
| USG.206030025 |  | Failed to send the verification code because your company has not subscribed to the SMS service. Obtain the verification code by email. | Please get the verification code through email. |
| USG.000000008 |  | The system is being upgraded and is temporarily inaccessible. Sorry for any inconvenience. | Please wait a while and try again. |
| USG.201000004 |  | The ID or entity is empty. | Please check whether the request parameters are correct. |
| USG.201000005 |  | The data does not exist. | Data does not exist, please confirm the correctness of the parameter. |
| USG.201030000 |  | The department does not exist. | Please confirm whether the entered Department exists. |
| USG.201030001 |  | The same-level department name already exists. | Use another department name or change the superior department. |
| USG.201030003 |  | The number of department levels reaches the maximum. | The department level is too large, please confirm the department level. |
| USG.201030004 |  | The upper-level department cannot be its subdepartment or itself. | Please confirm whether the parent department ID is correct. |
| USG.201030005 |  | The department contains users or hard terminals and cannot be deleted. | Delete all users and hardware terminals under the Department, or move them to other departments. |
| USG.201030006 |  | The root department cannot be deleted. | Please confirm whether the department ID to be deleted is correct. |
| USG.201030007 |  | The number of subdepartments of the department exceeds the maximum. | Delete unnecessary departments at the same level. |
| USG.201030008 |  | The departments of the same ID exist in an enterprise. | Please use other department codes to avoid duplication with existing department codes. |
| USG.201030009 |  | The specified accessible department list is empty or some departments do not exist. | Please confirm whether the request parameters are correct. |
| USG.201040000 |  | The user does not exist. | Please confirm whether the request parameters are correct. |
| USG.201040001 |  | The account already exists. | Please use other accounts to avoid conflicts with other accounts. |
| USG.201040003 |  | Only common users can be promoted to enterprise administrators. | Please confirm the parameters.Only common users can be promoted to enterprise administrators. |
| USG.201040004 |  | The default administrator cannot be deleted. | Please check whether the user account to be deleted is correct. |
| USG.201040005 |  | The number of users has reached the upper limit. Check the user quantity allowed by the resources you have purchased. | Please contact Huawei sales personnel to expand the number of enterprise users. |
| USG.201040006 |  | The account is not a common enterprise member or hard terminal user. | Please check whether the account is the correct user account. |
| USG.201040007 |  | Incorrect verification code. | Please confirm whether the verification code information is correct. |
| USG.201040008 |  | The account is not an administrator account. | Please use the enterprise administrator account to operate. |
| USG.201040011 |  | The verification code has been sent. Try again later. | The verification code has been sent. Please try again later. |
| USG.201040012 |  | The number of verification code check attempts has reached the upper limit. Your account has been locked. Try again later. | Please wait 30 minutes and try again. |
| USG.201040013 |  | Authentication timed out. Go back to the previous step to verify your identity using your mobile number or email address. | Please restart authentication and complete authentication within 3 minutes. |
| USG.201040017 |  | The user ID already exists. | Please use other user IDs to avoid conflicts with other user IDs. |
| USG.201040018 |  | The number of third-party whiteboard access accounts has reached the upper limit. Check the meeting resources that your enterprise has purchased. | Please check the conference resources purchased by the enterprise. |
| USG.201040022 |  | This user cannot be disabled, enabled, or deleted. | Please confirm whether the user account you want to operate is correct. |
| USG.201040024 |  | The user is not a common user. | Please confirm whether the user account is correct. |
| USG.201040026 |  | The email address cannot be empty. | Please fill in the correct user email address. |
| USG.201040027 |  | The email address and mobile number cannot be both empty. | At least one contact information must be entered for mobile phone number and email address. |
| USG.201050000 |  | The device does not exist. | Please confirm whether the request parameters are correct. |
| USG.201050001 |  | The SN already exists. | Please try to use the SN code of other devices. |
| USG.201050002 |  | The device name already exists. | Please try a different device name. |
| USG.201050004 |  | Devices of this type do not support the activation code. | Please confirm whether the device type to be activated is correct. |
| USG.201050005 |  | The number of terminals exceeds the upper limit. Check the purchased hard terminal resources. | Please check the purchased hardware terminal resources. |
| USG.201050006 |  | The hard terminal cannot be activated because the purchased hard terminal resources are insufficient. | Please check the purchased hardware terminal resources. |
| USG.201050010 |  | The number of device activation code reset times in a day has reached the maximum (5). | Please wait 24 hours and try again. |
| USG.201080000 |  | The cloud meeting room does not exist. | Please check whether the request parameters are correct. |
| USG.201080001 |  | Failed to enable the cloud meeting room. Check the purchased cloud meeting room packages. | Please check the purchased cloud conference room package resources. |
| USG.201080002 |  | The personal meeting ID has been allocated. Refresh the page and try again. | Please try a different personal cloud meeting ID. |
| USG.201080003 |  | Invalid personal meeting ID. | Please try a different personal meeting ID. |
| USG.201080004 |  | No cloud meeting room is allocated to the user. | Please confirm whether the cloud meeting room has been assigned to the user. |
| USG.201080005 |  | Failed to delete the cloud meeting room. The number of cloud meeting rooms cannot be less than that you have purchased. | Please confirm whether the request parameters are correct. |
| USG.201080006 |  | The host password must be different from the guest password. | Please confirm whether the request parameters are correct. |
| USG.201080012 |  | Only one cloud meeting room can be allocated to each hard terminal. | Please check whether the request parameters are correct. |
| USG.201080013 |  | Currently, hard terminals that cloud meeting rooms can be allocated to include TE10, TE20, HUAWEI Board, HUAWEI Bar 500, and HUAWEI Box. | Please check whether the input parameters comply with the rules described in the error message. |
| USG.206010025 |  | App ID authentication failed. | Please check whether the value of authorization header field is correct |
| USG.206010026 |  | The enterprise domain name for SSO authentication is already in use. | Please use other enterprise domain names to avoid conflicts with existing enterprise domain names. |
| MMC.118000000 |  | Authentication failed. | Please check whether the Token is valid, and try again after replacing the valid Token. |
| MMC.118000001 |  | Your session has timed out. Log in again. | Please check the value of the request header field x-auth-token |
| MMC.111114041 |  | User does not have recording permission. | Please contact the enterprise administrator to open the recording permissions |
| MMC.111070001 |  | Request error. | Check whether the request data is correct. |
| MMC.111070002 |  | You do not have the required permissions. Contact the enterprise administrator. | Please contact the enterprise administrator to open the permission. |
| MMC.111070003 |  | System processing failed. | Please submit the service ticket. |
| MMC.111070005 |  | The meeting does not exist. | Please check whether the meeting ID is correct or whether the meeting has started. |
| MMC.111070006 |  | The personal cloud meeting room does not exist. | The personal cloud meeting room does not exist. Please check the personal cloud meeting room. |
| MMC.111070007 |  | The meeting access number does not exist. | Please confirm whether the meeting access number entered is correct. |
| MMC.111070009 |  | The meeting password cannot be empty. | Please enter the correct password as prompted. |
| MMC.111070010 |  | You do not have the permissions required to view the meeting. | Please use the correct account to view the meeting information. |
| MMC.111070100 |  | An exception occurred when obtaining the meeting to be held. | Please submit the service ticket. |
| MMC.111070101 |  | An exception occurred when starting the meeting. | Please submit the service ticket. |
| MMC.111070102 |  | An exception occurred when applying for IVR resources. | Please submit the service ticket. |
| MMC.111070103 |  | An exception occurred when starting the IVR meeting. | Please submit the service ticket. |
| MMC.111070104 |  | An exception occurred when applying for participant resources. | Please submit the service ticket. |
| MMC.111070105 |  | An exception occurred when starting the meeting. | Please submit the service ticket. |
| MMC.111070106 |  | An exception occurred when creating the cascading channel. | Please submit the service ticket. |
| MMC.111070107 |  | An exception occurred when applying for resources to move the participant. | Please submit the service ticket. |
| MMC.111070108 |  | An exception occurred when starting the meeting. | Please submit the service ticket. |
| MMC.111070109 |  | An exception occurred when obtaining details of a meeting held using the cloud meeting room. | Please submit the service ticket. |
| MMC.111070110 |  | An exception occurred when inviting the participant. | Please submit the service ticket. |
| MMC.111070111 |  | The request token is empty. | Please check whether the request carries an authentication token. |
| MMC.111070112 |  | An exception occurred when renaming the participant. | Please submit the service ticket. |
| MMC.111070113 |  | An exception occurred when disconnecting the participant. | Please submit the service ticket. |
| MMC.111070114 |  | An exception occurred when disconnecting the participants. | Please submit the service ticket. |
| MMC.111070115 |  | An exception occurred when removing the participant. | Please submit the service ticket. |
| MMC.111070116 |  | An exception occurred when removing the participants. | Please submit the service ticket. |
| MMC.111070117 |  | An exception occurred when scheduling a recurring meeting. | Please submit the service ticket. |
| MMC.111070118 |  | An exception occurred when modifying the recurring meeting. | Please submit the service ticket. |
| MMC.111070119 |  | An exception occurred when creating a recurring meeting. | Please submit the service ticket. |
| MMC.111070120 |  | Failed to obtain the region information. | Please submit the service ticket. |
| MMC.111071001 |  | System processing failed. | Please submit the service ticket. |
| MMC.111071003 |  | Failed to create the meeting. Try again later. | Please check whether the request parameters are correct. |
| MMC.111071008 |  | Failed to query the meeting list. | Please submit the service ticket. |
| MMC.111071010 |  | The cloud meeting room ID cannot be modified. | Please check whether the parameter is modified correctly. |
| MMC.111071013 |  | The meeting start time cannot be earlier than the current system time. | Please check whether the start time is less than the current time. |
| MMC.111071014 |  | The start time exceeds the allowed range. | Please check whether the start time of the meeting appointment has exceeded the latest time allowed by the system. |
| MMC.111071016 |  | The list of IDs of recurring meetings to cancel cannot be empty. | Please check whether the request parameters are correct. |
| MMC.111071020 |  | Recurring meeting parameters must be carried for a recurring meeting. | Please check whether the request parameters are correct. |
| MMC.111071024 |  | Invalid email address. | Please check whether the request parameters are correct. |
| MMC.111071025 |  | Invalid mobile number. | Please check whether the request parameters are correct. |
| MMC.111071026 |  | The department name is too long. | Please check whether the request parameters are correct. |
| MMC.111071041 |  | The start date of the recurring meeting is empty. | Please check whether the request parameters are correct. |
| MMC.111071042 |  | The end date of the recurring meeting is empty. | Please check whether the request parameters are correct. |
| MMC.111071043 |  | Invalid period type for a recurring meeting. | Please check whether the request parameters are correct. |
| MMC.111071044 |  | Invalid interval for a recurring meeting. | Please check whether the request parameters are correct. |
| MMC.111071045 |  | The point parameter for a recurring meeting is empty. | Please check whether the request parameters are correct. |
| MMC.111071046 |  | Invalid point for a recurring meeting. | Please check whether the request parameters are correct. |
| MMC.111071052 |  | Anonymous login is locked. Try again later. | Anonymous login is locked, please try again later. |
| MMC.111071053 |  | Login using the link is locked. Try again later. | Link login locked, please try again later. |
| MMC.111071058 |  | The meeting has not started. | Guests can join the meeting after the meeting starts. |
| MMC.111071059 |  | The number of participants exceeds the upper limit. | Please purchase a more generous cloud meeting room, or control the number of participants. |
| MMC.111071060 |  | The enterprise has no concurrent participant resources configured and cannot use the personal meeting ID or random meeting ID to initiate a meeting. | Please purchase conference concurrent resources and try again. |
| MMC.111071061 |  | Parameter verification failed. | Please confirm whether the request parameters are correct. |
| MMC.111071062 |  | JSON conversion failed. | Please confirm whether the request parameters are correct. |
| MMC.111071063 |  | You have not been assigned any cloud meeting room. No meetings can be created. | Please check whether the cloud conference room has been assigned to the user. |
| MMC.111071065 |  | The meeting is in progress and cannot be edited. | Please check whether the meeting is in progress. |
| MMC.111071066 |  | The number of participants exceeds the upper limit. | Please confirm whether the current number of attendees has exceeded the upper limit. |
| MMC.111071067 |  | The meeting is in progress and cannot be canceled. | Please check whether the meeting is in progress. |
| MMC.111071068 |  | Failed to encrypt the meeting password. | Please submit the service ticket. |
| MMC.111071069 |  | No meeting in your selected time. | Please confirm whether the request parameters are correct. |
| MMC.111071070 |  | The live broadcast room cannot be changed for an occurrence of a recurring meeting. | Please confirm whether the request parameters are correct. |
| MMC.111071071 |  | Failed to end the meeting. | Please submit the service ticket. |
| MMC.111071072 |  | The meeting has been ended. | Please check whether the meeting has ended. |
| MMC.111071073 |  | Anonymous users are not allowed to join the meeting. | Please check the allowed incoming call range of the meeting. |
| MMC.111071074 |  | Only corporate users are allowed to join the meeting. | Please check the callInRestriction of the meeting. |
| MMC.111071075 |  | Only invited users are allowed to join the meeting. | Please check the callInRestriction of the meeting. |
| MMC.111071082 |  | The number of meetings has reached the maximum allowed limit. Each free enterprise can create up to 20 meetings per day. There is no limit on the number of meetings created by a paid enterprise. | Please upgrade your corporate account or create a meeting the next day. |
| MMC.111071117 |  | The enterprise is not in the whitelist and cannot call the API for querying the download link of recordings. | Please submit the service ticket. |
| MMC.111071118 |  | The recording file does not exist. | Please submit the service ticket. |
| MMC.111072001 |  | Failed to apply for meeting resources. | Please submit the service ticket. |
| MMC.111072002 |  | Failed to release meeting resources. | Please submit the service ticket. |
| MMC.111072003 |  | The meeting is being ended. | The meeting is currently ending, please wait. |
| MMC.111072005 |  | The meeting has not started. | Please confirm whether the meeting has started. |
| MMC.111072006 |  | The meeting has been ended. | Please confirm whether the conference ID is correct. |
| MMC.111072007 |  | Failed to invite the participant to the meeting. | Please submit the service ticket. |
| MMC.111072008 |  | The participant does not exist. | Please submit the service ticket. |
| MMC.111072009 |  | Failed to disconnect the participant. | Please submit the service ticket. |
| MMC.111072010 |  | The function is still being developed. Coming soon... | Please submit the service ticket. |
| MMC.111072011 |  | The meeting state is incorrect. | Please submit the service ticket. |
| MMC.111072019 |  | No participant can be moved. | Please submit the service ticket. |
| MMC.111072020 |  | The current meeting cannot be recorded. | Please confirm whether recording is allowed for this meeting. |
| MMC.111072021 |  | Recording resources are insufficient. | Please submit the service ticket. |
| MMC.111072022 |  | Failed to apply for recording resources. | Please submit the service ticket. |
| MMC.111072023 |  | No participant exists in the meeting. | Please make sure there is a participant for the meeting. |
| MMC.111072024 |  | Ensure that at least one participant has joined the meeting. | Ensure that at least one participant has joined the meeting. |
| MMC.111072025 |  | Voice meetings do not support this function. | Voice conference does not support this function. Please check whether the conference is a voice conference. If it is a voice conference, your current operation does not support it. |
| MMC.111072026 |  | Voice-only participant do not support this operation. | Please check whether the participant is a voice participant. If it is a voice participant, your current operation is not supported |
| MMC.111072027 |  | Voice-only participant cannot be displayed in the manually set continuous presence. | Please check whether the manually set multi screen contains the voice participant. If so, please remove it. |
| MMC.111072028 |  | At least one participant must be set in the manually set continuous presence. | Please check whether there is no participant in the manually set multi screen. |
| MMC.111072029 |  | At most one presentation screen is allowed in the manually set continuous presence. | Please check whether the manually set multiple screens contain multiple secondary flows. |
| MMC.111072031 |  | The number called to join the meeting, mobile number, and email address cannot be all empty. | Please confirm whether the request parameters are correct. |
| MMC.111072032 |  | The length of the number used for the participant to join the meeting exceeds the maximum value (127 characters). | Please confirm whether the request parameters are correct. |
| MMC.111072033 |  | The format of the number used for the participant to join the meeting is invalid. (SIP and tel number formats are supported.) | Please confirm whether the request parameters are correct. |
| MMC.111072034 |  | The length of the participant name exceeds the maximum (96 characters). | Please confirm whether the request parameters are correct. |
| MMC.111072035 |  | The participant role type is not within the allowed range [0,2]. | Please confirm whether the request parameters are correct. |
| MMC.111072038 |  | The value of whether to mute a participant after the participant joins the meeting is beyond the allowed range [0,1]. | Please confirm whether the request parameters are correct. |
| MMC.111072039 |  | The value of whether to automatically invite participants is beyond the allowed range [0,1]. | Please confirm whether the request parameters are correct. |
| MMC.111072040 |  | The host view type is not within the allowed range [0,2]. | Please confirm whether the request parameters are correct. |
| MMC.111072041 |  | The continuous presence mode is not within the allowed range [0,1]. | Please confirm whether the request parameters are correct. |
| MMC.111072042 |  | The time for displaying participants is not within the allowed range [10,120]. | Please confirm whether the request parameters are correct. |
| MMC.111072043 |  | The screen type cannot be empty. | Please confirm whether the request parameters are correct. |
| MMC.111072044 |  | Invalid screen type. | Please confirm whether the request parameters are correct. |
| MMC.111072045 |  | The value of the switch is not within the allowed range [0,1]. | Please confirm whether the request parameters are correct. |
| MMC.111072046 |  | The participant name cannot be empty. | Please confirm whether the request parameters are correct. |
| MMC.111072047 |  | The length of the participant name exceeds the maximum (64 characters). | Please confirm whether the request parameters are correct. |
| MMC.111072048 |  | Continuous presence is not supported. Contact the administrator to enable the related function on the MCU. | Please submit the service ticket. |
| MMC.111072049 |  | Waiting for the response times out. Try again. | Server processing timed out, please try again or contact SRE. |
| MMC.111072050 |  | The meeting is locked. | The current meeting is locked. You can contact the meeting host to unlock the meeting. |
| MMC.111072054 |  | The banner or caption type is empty. | Please confirm whether the request parameters are correct. |
| MMC.111072055 |  | The banner or caption content is empty. | Please confirm whether the request parameters are correct. |
| MMC.111072056 |  | The banner or caption content exceeds 2000 bytes. | Please confirm whether the request parameters are correct. |
| MMC.111072057 |  | Empty request body. | Please confirm whether the request parameters are correct. |
| MMC.111072058 |  | The screen index is greater than the total number of screens. | Please confirm whether the request parameters are correct. |
| MMC.111072059 |  | No host exists in the meeting. | Please check whether there is a moderator at present. |
| MMC.111072060 |  | Common participants do not support this operation. | The current operation only supports specific types of participant. Please contact SRE for details |
| MMC.111072061 |  | The host is viewing participant in turn and cannot be set to view a specific participant or continuous presence. | The current host has started polling to select other participant. Please stop the host polling first. |
| MMC.111072062 |  | The host type does not support this operation. | The previous operation only supports specific types of venues. Please contact SRE for details. |
| MMC.111072063 |  | The recording resource has been applied for. Wait for the recording resource to access the meeting. | Please submit the service ticket. |
| MMC.111072064 |  | Too many failed attempts. Your account has been locked. Try again in {{time}} seconds. | Please confirm whether the input is correct and try again later. |
| MMC.111072065 |  | The meeting ID does not exist or the password is incorrect. Check your input and try again. | Please enter the correct conference ID or password. |
| MMC.111072066 |  | The enterprise has not purchased the recording storage space. | Please purchase the recording space before starting the conference recording. |
| MMC.111072067 |  | Insufficient recording storage space in the enterprise. | Please delete the existing recording file or purchase more recording space. |
| MMC.111072069 |  | The host is not allowed to raise hands to speak. | Please check whether the operated person is the host. |
| MMC.111072070 |  | Guests are not allowed to perform this operation. | Please use the host's permission to perform this operation. |
| MMC.111072071 |  | You can perform this operation on yourself. | Please use the host role to operate. |
| MMC.111072072 |  | A participant without the meeting control capability cannot be set as the host. | The current venue has no conference control capability, please submit a ticket. |
| MMC.111072074 |  | On-premises participants cannot be the host. | On-premises participant cannot be the host. |
| MMC.111072075 |  | The meeting ends. The participant is disconnected. | Reason for hanging up the participant: end of the meeting. |
| MMC.111072076 |  | The participant is disconnected by the host. | Reason for hanging up the participant: host hangs up. |
| MMC.111072077 |  | The meeting is deleted by the host. The participant is disconnected. | Reason for hanging up the participant: host deletes meeting. |
| MMC.111072078 |  | The meeting is re-created. The participant is disconnected. | Reason for hanging up the participant: reconstruction conference. |
| MMC.111072079 |  | Failed to move the participant. The participant is disconnected. | Reason for hanging up the participant: failed to move the participant. |
| MMC.111072080 |  | Failed to invite the participant across regions. The participant is disconnected. | Reason for hanging up the participant: failed to invite the participant across regions. |
| MMC.111072081 |  | Failed to invite the participant. The participant is disconnected. | Reason for hanging up the participant: failed to invite the participant. |
| MMC.111072091 |  | The conference does not support simultaneous interpretation. | Please submit the service ticket. |
| MMC.111072092 |  | The current interpretation group of the conference is empty. | Please configure the interpretation group first. |
| MMC.111072114 |  | The client version is too early. The host cannot disable the camera. | Please upgrade the terminal to the latest version and try again. |
| MMC.111072115 |  | The host cannot disable the camera. | Please submit the service ticket. |
| MMC.111072116 |  | The client version is too early. The host cannot invite participants to enable the camera. | Please upgrade the terminal to the latest version and try again. |
| MMC.111072117 |  | The host cannot invite participants to enable the camera. | Please submit the service ticket. |
| MMC.111073001 |  | The user does not exist. | Please confirm whether the user information is correct. |
| MMC.111073003 |  | Failed to query the user information. | Please confirm whether the user information is correct. |
| MMC.111073005 |  | Failed to query the department. | Please submit the service ticket. |
| MMC.111073006 |  | Unstable network connection. Try again later. | Please submit the service ticket. |
| MMC.111073007 |  | The cloud meeting room cannot be used. Contact the enterprise administrator. | Please submit the service ticket. |
| MMC.111074001 |  | The host already exists. | There is already a host at the meeting. If you need to apply as a host, please release the current host first. |
| MMC.111074002 |  | You do not have the host permissions. | Please operate as meeting host. |
| MMC.111074003 |  | Failed to extend the meeting. The meeting duration has reached the maximum. | The current meeting duration has reached the maximum value of the system and cannot be extended. |
| MMC.111076001 |  | The meeting is disconnected by the host. | Reason for failure to invite the participant: hung up by host at a terminal. |
| MMC.111076002 |  | The participant is disconnected by the soft client administrator. | Reason for failure to invite the participant: hung up by host at a soft terminal. |
| MMC.111076003 |  | Exceeded the maximum number of participants in the cloud meeting room. | Reason for failure to invite the participant: exceeding the maximum number of participants in the cloud meeting room. |
| MMC.111076004 |  | The number of concurrent participants is insufficient. | Reason for failure to invite the participant: insufficient concurrent number of enterprises. |
| MMC.111076005 |  | The participant does not respond. | Reason for failure to invite the participant: no response from the participant. |
| MMC.111076006 |  | The participant does not exist. | Reason for failure to invite the participant: participant does not exist. |
| MMC.111076007 |  | The participant is offline. | Reason for failure to invite the participant: participant is offline. |
| MMC.111076008 |  | The participant is busy. | Reason for failure to invite the participant: participant is busy. |
| MMC.111076009 |  | The participant rejects the call. | Reason for failure to invite the participant: participant rejects the call. |
| MMC.111076010 |  | The participant is disconnected. | Reason for failure to invite the participant: participant is disconnected. |
| MMC.111076011 |  | Media resources are insufficient. | Reason for failure to invite the participant: media resources are insufficient. |
| MMC.111076012 |  | The PSTN service is not enabled. | Reason for failure to invite the participant: the PSTN service is not enabled. |
| MMC.111076013 |  | Failed to apply for corporate directory authentication information. | Please confirm whether you have access to the address book. |
| MMC.111076014 |  | The SIP call timed out. | Reason for failure to invite the participant: the SIP call timed out. |
| MMC.111076016 |  | The participant is disconnected by the meeting administrator on the Management Platform. | Reason for failure to invite the participant: the participant is disconnected by the meeting administrator on the Management Platform. |
| MMC.111076099 |  | Common error. | Please submit the service ticket. |
| MMC.111077001 |  | No recording device is found. | Please submit the service ticket. |
| MMC.111078000 |  | No Region site available. | Please submit the service ticket. |
| MMC.111078001 |  | No Global site is available. | Please submit the service ticket. |
| MMC.111078002 |  | Failed to distribute regions in multi-region mode. | Please submit the service ticket. |
| MMC.111079000 |  | Failed to parse the XML file. | Please submit the service ticket. |
| MMC.111079001 |  | Failed to parse the XML file for anonymous account allocation. | Please submit the service ticket. |
| MMC.111080001 |  | Incorrect parameters in the request message. | Please check whether the parameters are correct. |
| MMC.111080004 |  | The participant does not exist or has been deleted. | Please confirm whether the current participant has left the meeting. |
| MMC.111081001 |  | The participant is in a call. | Please check whether the current participant is already in the meeting. |
| MMC.111081002 |  | The meeting the participant belongs to does not exist or has ended. | Please check whether the current meeting has ended. |
| MMC.111081003 |  | An error occurred when the system applied for meeting resources. | Please submit the service ticket. |
| MMC.111081004 |  | An error occurred when the system released meeting resources. | Please submit the service ticket. |
| MMC.111081005 |  | An error occurred when the system applied for meeting resources. | Please submit the service ticket. |
| MMC.111081006 |  | Authentication failed. | Please confirm whether the Token is valid. Replace it with a valid Token and try again. |
| MMC.111081007 |  | The meeting has been locked. | The current meeting is locked. You can contact the meeting host to unlock the meeting. |
| MMC.111082001 |  | The meeting operation is not allowed. | Please submit the service ticket. |
| MMC.111083001 |  | The recording server does not exist. | Please submit the service ticket. |
| MMC.111089002 |  | Failed to parse the XML file for joining a meeting through a link. | Please submit the service ticket. |
| MMC.111090001 |  | Failed to join the data meeting. | Please submit the service ticket. |
| MMC.111090002 |  | Joining the data meeting timed out. | Please submit the service ticket. |
| MMC.111111001 |  | Disconnected due to no code stream received on the MCU. | Please submit the service ticket. |
| MMC.111111002 |  | Disconnected due to no stream received on the client. | Please submit the service ticket. |
| MMC.111111003 |  | Disconnected due to SIP timeout. | Please submit the service ticket. |
| MMC.111111004 |  | Disconnected due to WebSocket timeout. | Please submit the service ticket. |
| MMC.112010001 |  | System processing failed. | Please submit the service ticket. |
| MMC.112010002 |  | System processing failed. | Please submit the service ticket. |
| MMC.112010003 |  | System processing failed. | Please submit the service ticket. |
| MMC.112010004 |  | System processing failed. | Please submit the service ticket. |
| MMC.112010005 |  | System processing failed. | Please submit the service ticket. |
| MMC.112010006 |  | System processing failed. | Please submit the service ticket. |
| MMC.112010007 |  | System processing failed. | Please submit the service ticket. |
| MMC.112010008 |  | System processing failed. | Please submit the service ticket. |
| MMC.112010009 |  | System processing failed. | Please submit the service ticket. |
| MMC.112010010 |  | System processing failed. | Please submit the service ticket. |
| MMC.112010011 |  | System processing failed. | Please submit the service ticket. |
| MMC.112010012 |  | System processing failed. | Please submit the service ticket. |
| MMC.112010013 |  | System processing failed. | Please submit the service ticket. |
| MMC.112010014 |  | System processing failed. | Please submit the service ticket. |
| MMC.112010015 |  | The participant is disconnected because no streams are being transmitted. | Please submit the service ticket. |
| MMC.115021001 |  | Insufficient meeting resources of the system. | Please submit the service ticket. |
| MMC.115021002 |  | System processing failed. | Please submit the service ticket. |
| MMC.115021003 |  | System processing failed. | Please submit the service ticket. |
| MMC.115021004 |  | Insufficient meeting resources of the system. | Please submit the service ticket. |
| MMC.115021005 |  | Insufficient network bandwidth. | Please submit the service ticket. |
| MMC.115022000 |  | Insufficient meeting resources in the enterprise. | Please go to the enterprise homepage to view the resource usage. |
| MMC.115022001 |  | Insufficient meeting resources in the enterprise. | Please go to the enterprise homepage to view the resource usage. |
| MMC.115022003 |  | Insufficient meeting resources in the enterprise. | Please go to the enterprise homepage to view the resource usage. |
| MMC.115023001 |  | Insufficient meeting ID resources. | Please submit the service ticket. |
| MMC.115025001 |  | The live broadcast room has been occupied. Select another one. | The live broadcast room has been occupied. |
| MMC.115025002 |  | The live broadcast room has been deleted. Select another one. | The live broadcast room has been deleted. |
| MMC.115025003 |  | System processing failed. | Please submit the service ticket. |
| MMC.115029001 |  | System processing failed. | Please submit the service ticket. |
| MMC.115029004 |  | Incorrect meeting ID. | Please submit the service ticket. |
| MMC.115029005 |  | Duplicate resource applications. | Please submit the service ticket. |
| MMC.115029006 |  | Resources are being requested. | Please submit the service ticket. |
| MMC.115029999 |  | System processing failed. | Please submit the service ticket. |
| MMC.118000002 |  | Please contact the enterprise administrator to unlock the account. | Please submit the service ticket. |
| MMC.111071119 |  | The new time of the recurring meeting is invalid. | Please confirm whether the request parameters are correct. |
| MMC.111071120 |  | The meeting event subscription configuration in the enterprise is locked. | The event subscription configuration failed to enable. It exceeded the maximum number of times and entered the locked state. Please wait for one hour and try again. |
| MMC.111071121 |  | Failed to enable meeting event subscription in the enterprise. | Failed to enable the event subscription configuration. Please check whether the subscription address is correct and whether the network is connected. |
| MMC.111071124 |  | Failed to activate the meeting. The account is locked. | The number of failed activation meetings is too many. The account is locked. Please try again later. |
| MBI.000000004 |  | Invalid request. | Check whether the value of X-Access-Token in the request header is valid and whether the login user has administrator rights. |
| MBI.104000001 |  | Mandatory parameters are not specified. | Check whether the mandatory parameters in the request are missing and ensure that the mandatory parameters are not empty. |
| MBI.104000002 |  | Invalid parameter value. | Check whether the request parameter is out of the value range. |
| MBI.104000003 |  | The end time is earlier than the start time. | Check the start time or end time and ensure that the end time is later than the start time. |
| MBI.104000004 |  | Invalid meeting type. | Check whether the value of the conference type is correct. |
| MBI.104000005 |  | Invalid QoS type. | Check whether the value of the qos type is correct. |
| MBI.104000006 |  | Invalid sorting type. | Check whether the value of the sort type is correct. |
| MBI.104000007 |  | The ongoing meeting does not exist. | Check whether the UUID of the online conference is correct and whether the conference has ended. |
| MBI.104000008 |  | The historical meeting does not exist. | Check whether the UUID of the online conference is correct. |
| MBI.104000009 |  | The meeting UUID or participant ID is incorrect. | Check the conference type, conference UUID, and participant ID. Ensure that the conference type is correct and the participant ID belongs to the conference. |
| MBI.104000010 |  | The parameter contains invalid characters. | Check whether the parameter contains the following forbidden characters: () < > & ' " |
| MBI.104000011 |  | Invalid time unit. | Check whether the value of the timeUnit is correct. |
| MBI.104000012 |  | Invalid query category. | Check whether the value of the category is correct. |
| MBI.104000013 |  | Invalid start time or end time. | Check whether the value of startTime or endTime is correct. |
| MBI.104000014 |  | Invalid threshold type. | Check whether the value of threshold type is correct. |
| MBI.104000015 |  | The threshold type value is not specified. | Check whether the value of threshold type exists. |
| MBI.104030001 |  | You do not have the premium enterprise permissions. | This API can be invoked only by flagship enterprises. Upgrade to flagship. |
| MBI.105000001 |  | System busy. | The system is busy. Please try again later. |
| MBI.105000002 |  | Internal error. | Internal processing failed. Please submit the service ticket. |
| WSS.000000004 |  | Invalid request. | Illegal request. |
| WSS.301000000 |  | System internal invocation failed. | Internal processing failed. Please submit the service ticket. |
| WSS.301000001 |  | Image review failed. | Failed to pass image moderation, please try another one. |
| WSS.301000012 |  | The file format is not supported. | File format not supported, please try another one. |
| WSS.301000013 |  | The file size exceeds the limit. | The file size exceeds the limit, please try another one. |
| WSS.301000014 |  | Incorrect request parameters. | Parameter invalid, please check parameter. |
| WSS.301000015 |  | The service ID does not exist. | The business ID does not exist,please check business id. |
| WSS.301000016 |  | Frequent operations | The operation is too frequent, please try again later. |
| WSS.301000018 |  | Duplicate passwords. | The password is duplicated, please change another password. |
| WSS.301000019 |  | The user does not exist. | Invalid users, please check user. |
| WSS.301000020 |  | The number of panelists exceeds the maximum. | Attendees exceed limit, attendees should less than 100. |
| WSS.301000095 |  | Access denied. | Authentication failed. Please user permission. |
| WSS.301000099 |  | System processing failed. | Internal processing failed. Please submit the service ticket. |
| WSS.301000100 |  | The webinar does not exist. | The webinar does not exist. Please check webinar id. |
| WSS.301000101 |  | Operation conflict. The meeting is being changed. | Operation conflict. The conference is updating, please try later. |
| WSS.301000102 |  | Meetings in this state cannot be updated. | The webinar is not editable, please try later. |
| WSS.301000103 |  | Invalid cloud meeting room resource. | VMR invalid, please check VMR id. |
| WSS.301000601 |  | Upload failed. | File upload failed, please check the file. |
| WSS.301000602 |  | The number of files that can be uploaded has reached the maximum allowed limit. | Uploaded files exceeds th limit, please clean uploaded files. |
| USG.206110004 |  | The count of applications is over limit. | You can only apply for a maximum of ten applications. |
| USG.206110009 |  | Unauthorized access, application does not belong to the enterprise. | Check if the appId is correct. |

