# AAD (AAD) Error Codes

This file is the model error code table for all operations of the service AAD. The "Common Error Codes" section of each operation document references this file.

| Error Code | HTTP Status | Description | Solution |
| --- | --- | --- | --- |
| CNAD.00001000 | 400 | Invalid IP Address. | Check the parameters |
| CNAD.00001001 | 400 | Invalid SMN Topic. | Check the parameters |
| CNAD.00001002 | 400 | Package Name Already Exists. | Check the parameters |
| CNAD.00001003 | 400 | IP: {0} is in another package. | Check the parameters |
| CNAD.00001004 | 400 | IP: {0} has policy associated. | Check the parameters |
| CNAD.00001005 | 400 | Policy Name Already Exists. | Check the parameters |
| CNAD.00001006 | 400 | Duplicate IP. | Check the parameters |
| CNAD.00001007 | 400 | Duplicate CleanThreshold. | Check the parameters |
| CNAD.00001008 | 400 | Request Illegal. | Check the parameters |
| CNAD.00001009 | 400 | The IPs in list don't belong to the same region or aren't multicast IPs | Check the parameters |
| CNAD.00004000 | 400 | Resource is Being Used. | Check the parameters |
| CNAD.00004001 | 400 | IP is Being Used. | Check the parameters |
| CNAD.00004003 | 400 | Application Has Existed. | Check the parameters |
| CNAD.00004004 | 400 | Application is Being Approved. | Check the parameters |
| CNAD.00004005 | 400 | Application Denied. | Check the parameters |
| CNAD.00004006 | 400 | Application Approved. | Check the parameters |
| CNAD.00005000 | 400 | Package Unavailable. | Check the parameters |
| CNAD.00005001 | 400 | Quota Not Enough. | Apply for quota |
| CNAD.00005004 | 400 | The remaining traffic cleaning threshold of the instance is {0} Mbps. | Apply for quota |
| CNAD.00005006 | 400 | Resource Not Purchased. | Check the parameters |
| CNAD.00005007 | 400 | Cannot create policy. | Check the parameters |
| CNAD.00002000 | 401 | User Role Not Permitted. | Apply for authority |
| CNAD.00005002 | 403 | 5 change times has reached the maximum in a month. | No need to deal with it |
| CNAD.00005003 | 403 | 1 change times has reached the maximum in a day. | No need to deal with it |
| CNAD.00005005 | 403 | Instances of the non-VIC edition cannot be manually deleted. | No need to deal with it |
| CNAD.00003000 | 404 | Resource Not Found. | Check the parameters |
| CNAD.00003001 | 404 | Package Not Found. | Check the parameters |
| CNAD.00003002 | 404 | Policy Not Found. | Check the parameters |
| CNAD.00003003 | 404 | IP Not Found. | Check the parameters |
| CNAD.00003004 | 404 | IP Not in Package. | Check the parameters |
| CNAD.00003005 | 404 | Policy Not in Package. | Check the parameters |
| CNAD.00003006 | 404 | Application Not Found. | Check the parameters |
| CNAD.00003007 | 404 | Tenant Not Found. | Check the parameters |
| CNAD.00003008 | 404 | Clean Policy Not Found. | Check the parameters |
| CNAD.00000001 | 500 | Dependent Service Error. | Contact to administrator |
| TRAFFICHUB.10000200 | 200 | OK |  |
| TRAFFICHUB.10000201 | 201 | Created |  |
| TRAFFICHUB.10000400 | 400 | Param invalid |  |
| TRAFFICHUB.10060001 | 400 | Insufficient unblocking quota, The unblocked quota of the current day is used up or the remaining unblocked quota of the current month is 0 |  |
| TRAFFICHUB.10060002 | 400 | Unblocking is not allowed because the tenant risk is too high |  |
| TRAFFICHUB.10060003 | 400 | Unblocking is not allowed because the tenant level is insufficient |  |
| TRAFFICHUB.10060005 | 400 | IP {0} cannot be unblocked. You can manually unblock the IP address at {1}. For details about how to calculate the unblock interval, see the self-service unblock policy |  |
| TRAFFICHUB.10060006 | 400 |  |  |
| TRAFFICHUB.10060007 | 400 | Unblocking is not allowed because blocking ip address list is empty |  |
| TRAFFICHUB.10060008 | 400 | Unblocking is not allowed because ip address {0} is not blocked |  |

