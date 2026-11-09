# Cloudtest (Cloudtest) Error Codes

This file is the model error code table for all operations of the service Cloudtest. The "Common Error Codes" section of each operation document references this file.

| Error Code | HTTP Status | Description | Solution |
| --- | --- | --- | --- |
| CLOUDTEST.00010005 |  |  |  |
| CLOUDTEST.00012002 |  | Project id does not meet specifications | Check if the item id is a 32-bit character |
| CLOUDTEST.00013024 |  |  |  |
| CLOUDTEST.00013025 |  |  |  |
| CLOUDTEST.00013026 |  |  |  |
| CLOUDTEST.00014000 |  |  |  |
| CLOUDTEST.00014001 |  |  |  |
| CLOUDTEST.00014003 |  |  |  |
| CLOUDTEST.00015002 |  |  |  |
| CLOUDTEST.00017000 |  | Test case id does not meet specifications | Check if the test case id is a 32-bit character |
| CLOUDTEST.00017001 |  |  |  |
| CLOUDTEST.00017003 |  | Test plan id does not meet specifications | Check if the test plan id is a 32-bit character |
| CLOUDTEST.00017004 |  |  |  |
| CLOUDTEST.00017005 |  |  |  |
| CLOUDTEST.00017006 |  |  |  |
| CLOUDTEST.00017009 |  | Test case execution id does not meet specifications | Check if the test case execution id is within 32-bit characters |
| CLOUDTEST.00017011 |  |  |  |
| CLOUDTEST.00017012 |  | Service type list failed | Check if the requested service type list array length exceeds 10 |
| CLOUDTEST.00017013 |  |  |  |
| CLOUDTEST.00017014 |  |  |  |
| CLOUDTEST.00017015 |  |  |  |
| CLOUDTEST.00017016 |  |  |  |
| CLOUDTEST.00017017 |  |  |  |
| CLOUDTEST.00017019 |  | Duration does not meet requirements | Check if the parameter passed is an integer format |
| CLOUDTEST.00017020 |  |  |  |
| CLOUDTEST.00017021 |  |  |  |
| CLOUDTEST.00017032 |  | The processor id information does not meet the requirements | Check if the processor id is a 32-bit character |
| CLOUDTEST.00017036 |  |  |  |
| CLOUDTEST.00017038 |  | The service type used by the calling interface is non-compliant or does not exist | Check that the service type entered is correct |
| CLOUDTEST.00017051 |  |  |  |
| CLOUDTEST.00017054 |  |  |  |
| CLOUDTEST.00017055 |  |  |  |
| CLOUDTEST.00017056 |  |  |  |
| CLOUDTEST.00017057 |  |  |  |
| CLOUDTEST.00017058 |  | Use case results do not meet set requirements | Check if the value is 0, 1, 5, 6 |
| CLOUDTEST.00018001 |  |  |  |
| CLOUDTEST.00018002 |  |  |  |
| CLOUDTEST.00018004 |  |  |  |
| CLOUDTEST.00018005 |  |  |  |
| CLOUDTEST.00030001 |  | List of use case ids for batch operations is not compliant | Check if the number of use cases in the batch exceeds 50 and whether the single use case id is a 32-bit character |
| CLOUDTEST.00030002 |  | Entering service name does not meet specifications | Check if the input service name exceeds 16 characters |
| CLOUDTEST.00030004 |  |  |  |
| CLOUDTEST.00030007 |  |  |  |
| CLOUDTEST.00030037 |  |  |  |
| CLOUDTEST.00030038 |  |  |  |
| CLOUDTEST.00030040 |  |  |  |
| CLOUDTEST.00030041 |  |  |  |
| CLOUDTEST.00030043 |  | Entering a domain name does not meet specifications | Check if the input domain name starts with https / http or exceeds 128 characters |
| CLOUDTEST.00030044 |  |  |  |
| CLOUDTEST.00030045 |  |  |  |
| CLOUDTEST.00030047 |  |  |  |
| CLOUDTEST.00040008 |  |  |  |
| CLOUDTEST.00040011 |  |  |  |
| CLOUDTEST.00040012 |  |  |  |
| CLOUDTEST.00040014 |  | Test case name length does not meet set requirements | Check if the test case name meets 3-128 characters |
| CLOUDTEST.00060005 |  | The start time does not meet the requirements | Check if the passed parameter is a timestamp |
| CLOUDTEST.00060006 |  | End time does not meet requirements | Check if the passed parameter is a timestamp |
| CLOUDTEST.00060010 |  | The planned start time format is incorrect | Check if the time format is satisfied, XXXX-XX-XX |
| CLOUDTEST.00060011 |  | Planned end time format is incorrect | Check if the time format is satisfied, XXXX-XX-XX |
| CLOUDTEST.00070002 |  |  |  |
| CLOUDTEST.00070003 |  |  |  |
| CLOUDTEST.00070010 |  | Test plan name length does not meet requirements | Check if the entered test plan name exceeds 128 characters, or there are special characters such as # % & ( |
| CLOUDTEST.00088006 |  |  |  |
| CLOUDTEST.00013013 |  | The current user does not have permission to delete this type of test case |  |
| CLOUDTEST.00030003 |  | Insufficient user rights | Check if the current account is an account administrator |
| CLOUDTEST.00050001 |  | token is invalid | Check if the calling interface is using the latest token |
| CLOUDTEST.00013001 |  | The current user has no permission to change the test type | Select test cases with permission to add to the plan |
| CLOUDTEST.00013002 |  | There is a test service type in the plan that the current user does not have permission to operate |  |
| CLOUDTEST.00017022 |  | Case execution exception | Check if the case execution information in the request body is compliant |
| CLOUDTEST.00017023 |  | Case status update exception | Check if the case result update information in the request body is compliant |
| CLOUDTEST.00017024 |  | Repeat execution of all use cases in the request message | Check for duplicate test cases in the request body |
| CLOUDTEST.00017025 |  | Repeated update results for all use cases in the request message | Test case to check if there are duplicate update results in the request body |
| CLOUDTEST.00017026 |  | There is a duplicate use case in the request message | Check for duplicate test cases in the request body |
| CLOUDTEST.00017027 |  | Repeated update use case results in request information | Test case to check if there are duplicate update results in the request body |
| CLOUDTEST.00017028 |  | Repeated execution of a use case in the request message | Check the test case in the prompt for repeated execution issues |
| CLOUDTEST.00017029 |  | Repeated update of a use case in the request message | Check the test case in the prompt for repeated update results |
| CLOUDTEST.00030022 |  | The current user does not have permission to perform the operation | Check if it is the main account to perform the operation |
| CLOUDTEST.00030028 |  | Duplicate registered service name | The current service name already exists and cannot be registered repeatedly |
| CLOUDTEST.00030046 |  | Registration service has been deleted | The current service has been deleted and cannot be deleted repeatedly |
| CLOUDTEST.00040003 |  | Start time is greater than end time | Modify the start or end time |
| CLOUDTEST.00050000 |  | An internal exception occurred and the system was busy | Retry check function is available |
| CLOUDTEST.00070008 |  | Processor does not meet requirements | Modify processor to other roles |
| CLOUDTEST.00070009 |  | Duplicate test plan name | Modify plan name |
| CLOUDTEST.43040024 |  | Illegal parameter | Check whether the parameter is illegal |
| CLOUDTEST.43040025 |  | There is an exception inside the system, the system is busy | Please contact customer service staff for troubleshooting |
| CLOUDTEST.43040030 |  | Project does not exist | Check if the project exists |
| CLOUDTEST.43040091 |  | Failed to call third-party service | Please contact customer service staff for troubleshooting |
| CLOUDTEST.43040099 |  | Failed to call third-party service | Please contact customer service staff for troubleshooting |
| CLOUDTEST.43400102 |  | Incorrect file type | Please check if the file type is yaml or json format |
| CLOUDTEST.43400103 |  | File size is greater than 1M | Check if the file size is greater than 1M |
| CLOUDTEST.43400161 |  | Request body structure error | Check whether the request body structure is wrong |
| CLOUDTEST.43400171 |  | The request parameter does not meet specifications | Check whether the request parameters meet the specifications |
| CLOUDTEST.43400128 |  | Failed to call a third-party service to obtain the deployment private key | Please contact customer service staff for troubleshooting |
| CLOUDTEST.43400138 |  | The account is currently frozen for arrears, please renew the APITest service | Please check whether the account is in arrears |
| CLOUDTEST.43400139 |  | The 30-minute free quota for APITest has been used up, please open the APITest | Please check whether the account has been opened for APITest |
| CLOUDTEST.43400207 |  | System can not find the route | Check if the specified path is correct |
| CLOUDTEST.43400210 |  | Insufficient user rights | Check what permissions the user has in the current project |
| CLOUDTEST.43400218 |  | There is an exception inside the system, the system is busy | Please contact customer service staff for troubleshooting |
| CLOUDTEST.43400225 |  | The imported script template file does not conform to the Swagger specification | Check whether the imported script template file complies with the Swagger specification |
| CLOUDTEST.43400248 |  | The length of the test suite name does not meet specifications | Check whether the length of the test suite name is between 3-128 characters |
| CLOUDTEST.43400253 |  | There are non-compliant parameters in the input request | Check whether the parameters in the interface request meet the specifications |
| CLOUDTEST.43400323 |  | Failed to automatically generate test suite when importing yaml script | First check whether there is a defined interface in the yaml file. If the definition is normal, please contact customer service staff for troubleshooting |
| CLOUDTEST.43400324 |  | The number of use cases for importing yaml files exceeds the maximum value of 500 | Check whether the number of interfaces in the imported yaml file exceeds the maximum value of 500 |
| CLOUDTEST.43400333 |  | Project id does not meet specifications | Check if the item id is a 32-bit character |
| CLOUDTEST.43400334 |  | Warehouse id does not meet specifications | Check whether the warehouse id is a 32-bit character |
| CLOUDTEST.43400335 |  | The file path length does not meet the specification | Check if the file path length is between 6-128 characters |
| CLOUDTEST.43400336 |  | Warehouse branch length does not meet specifications | Check whether the warehouse branch length is between 3-100 characters |
| CLOUDTEST.43400337 |  | The start offset of the page does not meet specifications | Check if the starting offset value of the page is a pure number between 0-999 |
| CLOUDTEST.43400338 |  | The number of entries displayed on each page of the pagination does not meet the specification | Check whether the number of items displayed on each page of the pagination is a pure number between 1-200 |
| CLOUDTEST.00060002 |  | The keyword length exceeds the upper limit. See the handling suggestions. |  |
| CLOUDTEST.00060001 |  | Invalid pagination parameter. Only positive integers are allowed. |  |
| CLOUDTEST.00060012 |  | Invalid start offset or number of entries displayed on each page. |  |
| CLOUDTEST.43423108 |  | System busy. |  |
| CLOUDTEST.43421114 |  | Insufficient permissions. |  |
| CLOUDTEST.43421140 |  | Tenant account frozen. |  |
| CLOUDTEST.43421141 |  | Tenant account suspended. |  |
| CLOUDTEST.43421113 |  | Account frozen due to arrears. Renew the service. |  |
| CLOUDTEST.43421166 |  | The API test automation order status is abnormal. Enable the feature first. |  |
| CLOUDTEST.43421112 |  | The 30-minute quota for trial API test automation has been used up. Enable the feature first. |  |
| CLOUDTEST.43421142 |  | The current package has been disabled. Enable the API test automation feature first. |  |
| CLOUDTEST.43421148 |  | Basic project does not support CloudTest. |  |
| CLOUDTEST.43421098 |  | Invalid parameter {arg}. |  |
| CLOUDTEST.21400441 |  | The param projectId is error. |  |

