# TMS (TMS) Error Codes

This file is the model error code table for all operations of the service TMS. The "Common Error Codes" section of each operation document references this file.

| Error Code | HTTP Status | Description | Solution |
| --- | --- | --- | --- |
| TMS.0001 |  | System error. | Contact Technical Support |
| TMS.0002 |  | Bad request. | Enter the correct parameters |
| TMS.0003 |  | The user is unauthorized. | Check the username or password for obtaining the token |
| TMS.0004 |  | You do not have permissions to perform the operation. | Check whether the information and permissions of the user name or password for obtaining the token are correct |
| TMS.0005 |  | The resources requested cannot be found. | Please provide the correct resource ID |
| TMS.0006 |  | The request is Too much, try again later. | Reduce concurrency or try again later |
| TMS.0007 |  | Limit is invalid. | Enter the correct Limit parameter |
| TMS.0008 |  | Marker is invalid. | Enter the correct Marker parameter |
| TMS.0009 |  | Key is invalid. | Enter the correct Key parameter |
| TMS.0010 |  | Value is invalid. | Enter the correct Value parameter |
| TMS.0011 |  | Action is invalid. | Enter the correct Action parameter |
| TMS.0012 |  | Tags is empty. | Enter the correct Tags parameters |
| TMS.0013 |  | Empty element in Tags. | Enter the correct Tags parameters |
| TMS.0014 |  | Values is empty. | Enter the correct Values parameters |
| TMS.0016 |  | Values is too much. | Please check the value parameter |
| TMS.0017 |  | Offset is invalid. | Please check the offset parameter |
| TMS.0018 |  | Query Time Out. | Please try again later |
| TMS.1001 |  | The number of predefine tag exceeds the upper limit. | Reduce the number of predefined tags |
| TMS.1002 |  | Old_tag cannot be found. | Please check the Old_tag parameter |
| TMS.1003 |  | New_tag already exists. | Please check the New_tag parameter |
| TMS.1004 |  | Old_tag is empty. | Make sure the Old_tag parameter is not empty |
| TMS.1005 |  | Invalid key in Old_tag. | Please check whether the key in Old_tag is legal |
| TMS.1006 |  | Invalid value in Old_tag. | Please check whether the value in old_tag is legal |
| TMS.1007 |  | New_tag is empty. | Make sure the New_tag parameter is not empty |
| TMS.1008 |  | Invalid key in New_tag. | Please check whether the key in new_tag is legal |
| TMS.1009 |  | Invalid value in New_tag. | Please check whether the value in new_tag is legal |
| TMS.1010 |  | Order_field is invalid. | Please check if the Order_field parameter is legal |
| TMS.1011 |  | Order_method is invalid. | Please check if the Order_method parameter is legal |
| TMS.5058 |  | Tag inheritance is not enabled. | Enable the tag inheritance capability first. Then perform the operation. |
| TMS.5059 |  | The requested rule is not enabled (the rule does not exist). | Enable the rule first and then perform the operation. |
| TMS.5060 |  | Rules have been enabled. | The rule has been enabled and does not need to be repeated. |
| TMS.5061 |  | System rule. The operation is not allowed. | Please operate the normal inheritance rule. |
| TMS.5062 |  | The request does not contain valid operational area information. | Check whether the region information is correct. |
| TMS.5063 |  | Failed to create agency. | Check whether the user has the permission to create an agency. |
| TMS.5064 |  | An unexpected error occurred when calling FG. | Try again later. |
| TMS.5065 |  | Successfully created the dependency package in FG, but failed to obtain the dependency package version. | Check whether the FG cloud service is running properly. If yes, wait for a while and try again. |
| TMS.5066 |  | The requested region is not supported by the current rule. | Check the supported regions of the rule and ensure that the region where the operation is performed is supported. |
| TMS.6045 |  | The number of dependencies exceeds the maximum allowed limit. | Check if the number of dependencies exceeds the maximum allowed limit. |
| TMS.6014 |  | Reading the storeObject timeout.Use larger memory. | Increases the memory size of a function. |
| TMS.6061 |  | The function already exists. | Check if the function is created repeatedly |
| TMS.6041 |  | The number of functions exceeds the maximum allowed limit. | Check if the number of functions exceeds the maximum allowed limit. |
| TMS.6052 |  | The specified function version does not exist. | Check if the version does not exist. |
| TMS.6002 |  | The user function failed to run. | Check your own code according to the error information. |
| TMS.6010 |  | Invoke timed out. | Check the reason for function timeout and the configured timeout period. |
| TMS.6501 |  | The agency settings of the function are incorrect. | Please check whether the agency settings for the request function are correct. |
| TMS.6307 |  | The trigger name already exists. | Check if the trigger name is duplicate |
| TMS.6403 |  | Forbidden. | Check user operation permissions |

