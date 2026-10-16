# BCC (BCC) Error Codes

This file is the model error code table for all operations of the service BCC. The "Common Error Codes" section of each operation document references this file.

| Error Code | HTTP Status | Description | Solution |
| --- | --- | --- | --- |
| BCC.00000001 | 400 | Client request parameters are incorrect. | Refer to the API documentation to input the correct parameters. |
| BCC.00000002 | 400 | Client request parameters are not in the correct JSON format. | Modify the JSON parameter format. |
| BCC.00000003 | 400 | Resource not found. | Please confirm whether the resource actually exists. |
| BCC.00000004 | 400 | The specified region is not yet open for service. | Confirm whether the resource's region is in the supported list. |
| BCC.00000005 | 400 | Delegation not found. | Please confirm whether the IAM delegation exists. |
| BCC.00000006 | 400 | Delegation not found. | Please confirm whether the IAM delegation exists. |
| BCC.00000009 | 400 | Request path does not include tenant domain ID. | Check the access URI. |
| BCC.00000400 | 400 | Request parameter error. | Check the request parameters. |
| BCC.01030001 | 400 | Resource level name conflict. | Modify the new name and request again. |
| BCC.01030008 | 400 | Each domain can create a maximum of 20 resource levels. | Please confirm whether the resource level quantity exceeds the specification. |
| BCC.02010001 | 400 | Each domain can create a maximum of 10 compliance rules. | Please confirm whether the compliance rule quantity exceeds the specification. |
| BCC.02010002 | 400 | When the unit is week, the interval value must be 1. | Check the request parameters. |
| BCC.02010003 | 400 | The timePerDay value must be between 1 and 24. | Check whether the timePerDay parameter is valid. |
| BCC.02010004 | 400 | The retention parameter for local backup must be between 2 and 9999. | Check the request parameters. |
| BCC.02010005 | 400 | The retention parameter for remote backup must be between 2 and 9999. | Check the request parameters. |
| BCC.02010006 | 400 | System-built compliance rules cannot be updated. | System-built compliance rules cannot be updated. |
| BCC.02010007 | 400 | Compliance rules bound to resource level rules cannot be deleted. | Please unbind the compliance rules from the resource first. |
| BCC.02010008 | 400 | System-built compliance rules cannot be deleted. | System-built compliance rules cannot be deleted. |
| BCC.02030001 | 400 | Synchronous creation of CBR policy failed. | Check whether the CBR service is normal. |
| BCC.02030002 | 400 | Synchronous update of CBR policy failed. | Check whether the CBR service is normal. |
| BCC.02030003 | 400 | Synchronous deletion of CBR policy failed. | Check whether the CBR service is normal. |
| BCC.02040001 | 400 | Specified compliance rule ID not found. | Please confirm whether the specified compliance rule exists. |
| BCC.02040002 | 400 | Invalid date format. | Please check whether the date format is correct. |
| BCC.03000001 | 400 | Invalid date format. | Please check whether the date format is correct. |
| BCC.03010001 | 400 | Target template not found. | Please check whether the template exists. |
| BCC.03010002 | 400 | Report settings content not changed. | Please confirm the report settings content of this request. |
| BCC.03010004 | 400 | Report settings name already exists. | Please modify the name parameter again. |
| BCC.03040001 | 400 | Template content not changed. | Please confirm the template content of this request. |
| BCC.03040002 | 400 | Invalid template item. | Please confirm whether the template item parameters are valid. |
| BCC.03040003 | 400 | Report settings template is already bound and cannot be deleted. | Please unbind first. |
| BCC.03040005 | 400 | Template name already exists. | Please modify the name parameter again. |
| BCC.03040006 | 400 | Each domain can create a maximum of 10 templates. | Please confirm whether the template quantity exceeds the specification. |
| BCC.03040007 | 400 | Missing template type parameter. | Please supplement the template type parameter. |
| BCC.00000007 | 403 | API access is not permitted. | Please activate the BCC service first. |
| BCC.00000008 | 403 | API access is not permitted. | Please activate the BCC service first. |
| BCC.02010009 | 404 | Compliance rule does not exist. | Please confirm whether the compliance rule exists. |
| BCC.02020001 | 404 | Organization policy does not exist. | Please confirm whether the organization policy exists. |
| BCC.02030004 | 404 | Policy does not exist. | Please confirm whether the policy exists. |
| BCC.02040003 | 404 | CBR repository not found. | Please confirm whether the CBR repository exists. |
| BCC.03010003 | 404 | Report settings not found. | Please confirm whether the report settings exist. |
| BCC.03020001 | 404 | Report not found. | Please confirm whether the report exists. |
| BCC.03030001 | 404 | Task not found. | Please confirm whether the task exists. |
| BCC.03040004 | 404 | Template not found. | Please confirm whether the template exists. |
| BCC.02010010 | 409 | Compliance rule name conflict. | Modify the new name and request again. |
| BCC.00000500 | 500 | Internal BCC system error. | Provide specific API and contact oncall for resolution. |

