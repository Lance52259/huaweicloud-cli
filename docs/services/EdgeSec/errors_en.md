# EdgeSec (EdgeSec) Error Codes

This file is the model error code table for all operations of the service EdgeSec. The "Common Error Codes" section of each operation document references this file.

| Error Code | HTTP Status | Description | Solution |
| --- | --- | --- | --- |
| EdgeSec.00000001 | 500 | Service inner error | Contact huawei technical support. |
| EdgeSec.00000002 | 401 | An error occurred when obtaining IAM system parameters. | Contact huawei technical support. |
| EdgeSec.00000003 | 401 | Failed to obtain the IAM context. | Contact huawei technical support. |
| EdgeSec.00000004 | 401 | Failed to obtain the IAM token. | Contact huawei technical support. |
| EdgeSec.00000005 | 400 | Invalid parameters | Check parameter or contact huawei technical support. |
| EdgeSec.00000006 | 500 | Failed to send the request. | Please retry or contact huawei technical support. |
| EdgeSec.00000007 | 400 | Invalid domain name scheduling status. | Contact huawei technical support. |
| EdgeSec.00000009 | 400 | Invalid domain name | Check domain. |
| EdgeSec.00000010 | 500 | The service return is empty. | Please retry or contact huawei technical support. |
| EdgeSec.00000012 | 400 | Invalid service area. | Check domain and bought product area type. |
| EdgeSec.00000013 | 500 | Please try again | Please try again. |
| EdgeSec.00000014 | 400 | he current enterprise project does not support this operation. | Check the permissions of the current enterprise project. |
| EdgeSec.00000015 | 400 | All enterprise projects do not support write operations | Check the permissions of all enterprise projects. |
| EdgeSec.00000016 | 400 | Invalid request of the tag management system. | Check the input parameters of the request or contact Huawei technical support. |
| EdgeSec.00000017 | 400 | Duplicate resource ID. | Check the resource ID in the request input parameter or contact Huawei technical support. |
| EdgeSec.00000018 | 400 | The current version supports only default enterprise project management resources. | Use the default enterprise project manage resource. |
| EdgeSec.00000019 | 400 | Tags cannot be managed because edge security resources are frozen. | Unfreeze edge security resources. |
| EdgeSec.00000020 | 401 | The project ID and x-auth-token do not match. | Check the project ID and x-auth-token. |
| EdgeSec.00010001 | 401 | Failed to obtain the IAM project. | Log in to HUAWEI CLOUD using the current account and check the items in Unified Authentication. If the items do not exist, contact HUAWEI CLOUD technical support. |
| EdgeSec.00010002 | 401 | The current project does not support the WAF function. | Contact Huawei cloud technical support. |
| EdgeSec.00010003 | 400 | The domain name does not support this function. | Check the domain name |
| EdgeSec.00010004 | 400 | The domain name already exists. | Check the domain name. |
| EdgeSec.00020001 | 400 | To enable domain name anti-DDoS, you need to enable WAF defense first. | Enabling WAF Protection for a Domain Name |
| EdgeSec.00020002 | 400 | The DDoS domain name already exists. | Check the domain name. |
| EdgeSec.00030001 | 400 | Failed to query protection data. | Check the query parameters. |
| EdgeSec.00030002 | 400 | Failed to query protection data. | Check the query parameters. |
| EdgeSec.00030003 | 400 | An error occurred when querying the protection data type. | Check the protection data type. |
| EdgeSec.00040004 | 400 | The user has subscribed to the product. | Do not purchase the product repeatedly or contact Huawei technical support. |
| EdgeSec.00040007 | 400 | The edge security service has been unsubscribed or frozen. You do not have the permission to perform this operation. | Purchase edge security products or contact Huawei technical support. |
| EdgeSec.00040008 | 400 | The user has not purchased the edge security product. | Purchase edge security products or contact Huawei technical support. |
| EdgeSec.00040009 | 400 | The region of the purchased edge security product does not match the domain name. | Check the region where the domain name is located or purchase edge security products in the correct region. |
| EdgeSec.00040010 | 400 | Insufficient resources | Recharge resources or delete unnecessary resources. |
| EdgeSec.00040011 | 400 | Releasing resources. | Please wait a moment |
| EdgeSec.00040012 | 400 | The account is restricted and the current product cannot be purchased. | Contact HUAWEI CLOUD customer service. |
| EdgeSec.00050001 | 400 | The domain name is being scheduled. Please wait. | Please wait a moment |
| WAF.00011001 | 400 | Bad request | Check param |
| WAF.00011002 | 400 | The URL format is incorrect | Check URL format |
| WAF.00011003 | 400 | Request body format error: missing parameter and illegal value in body | Check request body |
| WAF.00011004 | 400 | Illegal ID | Check ID |
| WAF.00011005 | 400 | Illegal name | Check name |
| WAF.00011006 | 400 | Illegal domain name | Check domain name |
| WAF.00011007 | 400 | Illegal port | Check the port and IP address format |
| WAF.00011008 | 400 | Illegal protection status | Check whether the protection state is in the range of enumeration value |
| WAF.00011009 | 400 | Illegal access status | Check whether the access status is in the range of enumeration value |
| WAF.00011010 | 400 | Illegal offset or limit number | Check whether the starting line or limit number is within the range |
| WAF.00011011 | 400 | Illegal page number or number of entries per page | Check if page number or number of items per page are in range |
| WAF.00011012 | 400 | Invalid parameter | Check the parameters |
| WAF.00011013 | 400 | Illegal description format | Check description format |
| WAF.00011014 | 400 | Request header format error: missing parameter and illegal value in header | Check header required parameters |
| WAF.00014012 | 400 | The website has not been put on record | Filing website |
| WAF.00012001 | 400 | Illegal token | Check whether the token is correct |
| WAF.00012002 | 400 | Inconsistency between project_id and token | Check  Consistency of project_id and token |
| WAF.00012003 | 400 | No permission | Assign WAF required permissions to account |
| WAF.00012004 | 400 | Account freezing | Account unfreezing |
| WAF.00012005 | 400 | Unsubscribed | Subscribe to WAF service first |
| WAF.00012006 | 400 | No permission | Check the PDP authority of the account |
| WAF.00012007 | 400 | JWT certification off | Open JWT certification |
| WAF.00012008 | 400 | Illegal JWT token | Check whether the account has JWT permission |
| WAF.00012009 | 400 | JWT authentication failed | Give the account authorization first |
| WAF.00012010 | 400 | eps.all.not.support | Open the write permission of enterprise project |
| WAF.00013001 | 400 | Insufficient function quota | Purchase function quota upgrade package |
| WAF.00013002 | 400 | Function not supported | nothing |
| WAF.00013003 | 400 | Port not supported | Port conversion via ELB |
| WAF.00013004 | 400 | Protocol not supported | Through ELB conversion protocol |
| WAF.00013005 | 400 | Pan domain name not supported | Use specific domain names |
| WAF.00013006 | 400 | IPv6 is not supported | The current version does not support IPv6 |
| WAF.00014001 | 400 | Resource not found | The resource has been deleted or does not exist |
| WAF.00014002 | 400 | Resource already exists | Resource already exists |
| WAF.00014003 | 400 | Failed to open protection | Check domain name protection status |
| WAF.00014004 | 400 | Failed to access WAF | Modify DNS resolution |
| WAF.00014005 | 400 | Bypasswaf failed | Check the protection status and try again |
| WAF.00014006 | 400 | Agent configuration error | Reconfigure the agent correctly and try again |
| WAF.00014007 | 400 | Domain name conflict | Check that the domain name already exists in the website configuration |
| WAF.00014008 | 400 | The same domain name, but the certificate is inconsistent | Use the same certificate |
| WAF.00014009 | 400 | The interface does not exist | Check interface URL |
| WAF.00014010 | 400 | Port and protocol mismatch | Select the matching protocol and port |
| WAF.00014011 | 400 | It is forbidden to add the protection website, and the domain name is blacklisted | nothing |
| WAF.00013007 | 400 | Insufficient tenant quota | Purchase quota upgrade package |
| WAF.00014013 | 400 | Exclusive IP configuration error | Check exclusive IP configuration |
| WAF.00014014 | 400 | exclusive.ip.config.error | Check exclusive IP configuration |
| WAF.00010001 | 500 | Internal error | Contact Huawei technical support |
| WAF.00010002 | 500 | Internal error | Contact Huawei technical support |
| WAF.00010003 | 500 | Failed to create or modify CNAME | Contact Huawei technical support |
| WAF.00010004 | 500 | Failed to get OBS file download link | Contact Huawei technical support |
| WAF.00021002 | 400 | The URL format is incorrect | It is recommended to modify the URL in the request body parameter to the standard URL and debug again |
| WAF.00021003 | 400 | The request body parameter is incorrect | It is recommended that you verify the parameters according to the document before initiating debugging |
| WAF.00021004 | 400 | The unique identifier ID format is incorrect | It is recommended to follow the correct instructions in the documentation to obtain the ID |
| WAF.00021005 | 400 | The name parameter format is incorrect | Check the format of name, which can only be composed of letters, numbers, -_ And. Cannot exceed 64 characters in length |
| WAF.00021006 | 400 | The domain name format is incorrect | Domain name can only be composed of letters, numbers, -_ And. Cannot exceed 64 characters in length |
| WAF.00021007 | 400 | The back-end protocol format is incorrect | The back-end protocol can only be configured as HTTP or HTTPS and must be capitalized |
| WAF.00021008 | 400 | The source port format is incorrect | Check whether the configured port is empty and whether the target port is in the range of 0-65535 |
| WAF.00021009 | 400 | Incorrect IP format | Check whether the IP format meets the standard format of IPv4 or IPv6 |
| WAF.00021010 | 400 | Server configuration exception | Check whether the server configuration is empty and whether the quantity is in the range of 1-80 |
| WAF.00021012 | 400 | The URL format in the rule configuration is incorrect | It is recommended to modify the URL in the request body parameter to the standard URL and debug again |
| WAF.00021013 | 400 | The HTTPS certificate has expired | It is recommended to upload the unexpired certificate again |
| WAF.00021014 | 400 | Illegal protective action | It is recommended to configure protection actions according to the enumerated values in the document |
| WAF.00021015 | 400 | Illegal rule status | It is recommended to modify the rule status according to the rule status enumeration value in the document |
| WAF.00021016 | 400 | Description exception | It is recommended to use standard Chinese and English grammar for description |
| WAF.00021017 | 400 | Incorrect rule configuration | It is recommended to configure protection rules according to the documentation in the help center |
| WAF.00021018 | 400 | Incorrect reference table configuration | It is recommended to configure the reference table according to the documentation in the help center |
| WAF.00021019 | 400 | Incorrect line configuration | It is recommended to configure the line according to the documentation in the help center |
| WAF.00021020 | 400 | Paging parameter error | It is recommended to fill in pagination parameters according to the documents in the help center |
| WAF.00021021 | 400 | error_description_en | solution_en |
| WAF.00022001 | 404 | Resource does not exist | It is recommended to check the resource status on the console or ask for Huawei technical support |
| WAF.00022002 | 400 | Resource already exists | It is recommended to check whether the created resource already exists in the console |
| WAF.00022003 | 400 | The resource is in use | Remove the relationship between the resource and the user before deleting the resource |
| WAF.00022004 | 400 | Rule conflict | Check whether the target rule conflicts with the existing rule |
| WAF.00022005 | 403 | Insufficient resources | It is recommended to purchase the upgrade package of corresponding resources |
| WAF.00020001 | 500 | Service internal exception | It is recommended to try again in five minutes |
| WAF.00020002 | 500 | System busy | It is recommended to try again in five minutes |

