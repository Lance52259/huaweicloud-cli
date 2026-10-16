# EPS (EPS) Error Codes

This file is the model error code table for all operations of the service EPS. The "Common Error Codes" section of each operation document references this file.

| Error Code | HTTP Status | Description | Solution |
| --- | --- | --- | --- |
| EPS.0000 |  | The system is busy, please try again later. | Contact Technical Support |
| EPS.0001 |  | System error. | Contact Technical Support |
| EPS.0002 |  | Bad request. | Enter the correct parameters |
| EPS.0003 |  | Unauthorized user. | Check the username or password for obtaining the token |
| EPS.0004 |  | Permission error. | Check whether the information and permissions of the user name or password for obtaining the token are correct |
| EPS.0005 |  | Requested resources not found. | Please provide the correct resource ID |
| EPS.0006 |  | The request is too much, try again later. | Reduce concurrency or try again later |
| EPS.0007 |  | Invalid enterprise project name. | Enter the correct enterprise project name |
| EPS.0008 |  | Invalid enterprise project description. | Enter the correct enterprise item description information |
| EPS.0009 |  | The number of enterprise project exceeds the upper limit. | Unable to continue creating enterprise projects after quota is exhausted |
| EPS.0010 |  | The enterprise project name already exists. | Enter a new enterprise project name |
| EPS.0011 |  | Invalid domain ID. | Please check DomainID |
| EPS.0012 |  | The default enterprise project cannot be modified. | Do not edit the default enterprise project |
| EPS.0013 |  | Invalid action. | Enter the correct Action parameters |
| EPS.0014 |  | The disabled enterprise project cannot be modified | Select enabled enterprise items to modify |
| EPS.0015 |  | The default enterprise project does not support the operation. | Do not start and stop the default enterprise project |
| EPS.0016 |  | Failed to disable the enterprise project because it contains AS groups. | Do not deactivate enterprise projects that are using AS |
| EPS.0017 |  | Invalid limit. | Enter an appropriate limit value |
| EPS.0018 |  | Invalid offset. | Enter an appropriate offset value |
| EPS.0019 |  | Query timed out. | It may be due to the timeout of querying the ECS resource list or the timeout of querying the CES alarm on the monitor screen. Please try again later or check whether the peer service is normal. If the problem cannot be solved, please contact technical support. |
| EPS.0020 |  | Empty project list. | Please fill in the project list |
| EPS.0021 |  | Duplicated elements in the project list. | Please check the item list |
| EPS.0022 |  | Invalid project ID. | Please fill in the correct project ID |
| EPS.0023 |  | Empty resource type list. | Please fill in the resource list |
| EPS.0024 |  | Duplicated elements in the resource type list. | Please check the resource list |
| EPS.0025 |  | Invalid element in the resource type list. | Please modify the resource type |
| EPS.0026 |  | Invalid element in the project list. | Please verify and modify the projects list |
| EPS.0027 |  | Invalid element in the matches list. | Please fill in the correct element |
| EPS.0028 |  | Duplicated keys in the matches list. | Please delete duplicate keys |
| EPS.0029 |  | Invalid key in the matches list. | Please fill in the correct key |
| EPS.0030 |  | Invalid value in the matches list. | Please fill in the correct value |
| EPS.0031 |  | Invalid resource type. | Please fill in the correct resource type |
| EPS.0032 |  | Invalid resource ID. | Please fill in the correct resource ID |
| EPS.0033 |  | unsupported project or resource type. | Please fill in the correct resource type or project |
| EPS.0034 |  | The disabled enterprise project cannot have the resources added. | Please enable the enterprise project first or add resources to other enterprise projects |
| EPS.0035 |  | Invalid query param of with supported region or resource type. | Please check the request parameters |
| EPS.0036 |  | Invalid query param of with supported region or resource type. | Enterprise project cannot be deactivated because there are outstanding orders |
| EPS.0037 |  | Failed to stop this enterprise project because you have incomplete orders. | Enter the correct value of status |
| EPS.0038 |  | Operation failed. No project ID is allowed in Global service resource types. | Please check the request parameters |
| EPS.0039 |  | You do not have permissions to perform this operation. The required permission is: | Please contact the administrator |
| EPS.0040 |  | Request remoteAddr is not match. | Please check the request address |
| EPS.0041 |  | Conflict. | Please try again later |
| EPS.0042 |  | The request body length is too long. The maximum length allowed is 200 KB. | The request body cannot exceed 200KB |
| EPS.0043 |  | Name already exists. | Please re-enter the enterprise project name |
| EPS.0044 |  | Invalid enterprise project id. | Please re-enter Enterprise Project ID |
| EPS.0045 |  | Method args exist null. | Please check the parameters |
| EPS.0046 |  | Method return value is null. | Please contact service support |
| EPS.0047 |  | Invalid namespace. | Please contact service support |
| EPS.0048 |  | Unexpected datasource error. | Please contact service support |
| EPS.0049 |  | Invalid json. | Please contact service support |
| EPS.0069 |  | The enterprise project is not exist. | Please check the Enterprise Project ID |

