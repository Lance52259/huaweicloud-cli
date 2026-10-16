# WAF (WAF) Error Codes

This file is the model error code table for all operations of the service WAF. The "Common Error Codes" section of each operation document references this file.

| Error Code | HTTP Status | Description | Solution |
| --- | --- | --- | --- |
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
| WAF.00011015 | 400 | Illegal spec code of WAF | Replacing Valid WAF Specifications |
| WAF.00011016 | 400 | Duplicated name | Change the name |
| WAF.00011017 | 400 | IPv6 defense cannot be disabled | Enable IPv6 defense |
| WAF.00011018 | 400 | Illegal action type | Replace a valid defense action type |
| WAF.00011019 | 400 | Illegal certificate | Use a valid certificate |
| WAF.00011020 | 400 | Invalid CVE ID | Use a valid CVE ID |
| WAF.00011021 | 400 | Certificate has expired | Replacing an Unexpired Certificate |
| WAF.00011022 | 400 | Illegal GOCM ACTION | Check the action in the GOCM ticket and use a correct and valid action rule |
| WAF.00011023 | 400 | It is not allowed to purchase twice | It is not allowed to purchase twice |
| WAF.00012001 | 400 | Illegal token | Check whether the token is correct |
| WAF.00012002 | 400 | Inconsistency between project_id and token | Check  Consistency of project_id and token |
| WAF.00012003 | 401 | No permission | Assign WAF required permissions to account |
| WAF.00012004 | 403 | Account freezing | Account unfreezing |
| WAF.00012005 | 403 | Unsubscribed | Subscribe to WAF service first |
| WAF.00012006 | 403 | No permission | Check the PDP authority of the account |
| WAF.00012007 | 403 | JWT certification off | Open JWT certification |
| WAF.00012008 | 401 | Illegal JWT token | Check whether the account has JWT permission |
| WAF.00012009 | 401 | JWT authentication failed | Give the account authorization first |
| WAF.00012010 | 403 | eps.all.not.support | Open the write permission of enterprise project |
| WAF.00012011 | 403 | No cop permission | Check the COP permission |
| WAF.00012012 | 403 | The target enterprise project has not subscribed to the cloud-mode WAF instance | Subscribe to a cloud-mode WAF instance |
| WAF.00012013 | 403 | The target enterprise project has not subscribed to the dedicated WAF instance | Subscribe to the dedicated WAF instance |
| WAF.00013001 | 403 | Insufficient function quota | Purchase function quota upgrade package |
| WAF.00013002 | 403 | Function not supported | nothing |
| WAF.00013003 | 403 | Port not supported | Port conversion via ELB |
| WAF.00013004 | 400 | Protocol not supported | Through ELB conversion protocol |
| WAF.00013005 | 403 | Pan domain name not supported | Use specific domain names |
| WAF.00013006 | 403 | IPv6 is not supported | The current version does not support IPv6 |
| WAF.00013007 | 403 | Insufficient tenant quota | Purchase quota upgrade package |
| WAF.00013008 | 403 | The selected product has been sold out | Change Product Specification |
| WAF.00013009 | 403 | Forbidden to degrade, current host num exceeds degraded quota | Reduce domain name usage |
| WAF.00013010 | 400 | Custom rule set does not support for shared policy | nothing |
| WAF.00013011 | 403 | Insufficient root domain quota, please purchase expansion package or upgrade specification | purchase expansion package or upgrade specification |
| WAF.00013012 | 403 | Insufficient port quota, please purchase expansion package or upgrade specification | please purchase expansion package or upgrade specification |
| WAF.00013013 | 403 | Insufficient domain quota, please purchase expansion package or upgrade specification | please purchase expansion package or upgrade specification |
| WAF.00013014 | 403 | Insufficient policy quota | Purchase the domain name expansion package or upgrade the specification |
| WAF.00014001 | 404 | Resource not found | The resource has been deleted or does not exist |
| WAF.00014002 | 400 | Resource already exists | Resource already exists |
| WAF.00014003 | 400 | Failed to open protection | Check domain name protection status |
| WAF.00014004 | 400 | Failed to access WAF | Modify DNS resolution |
| WAF.00014005 | 400 | Bypasswaf failed | Check the protection status and try again |
| WAF.00014006 | 400 | Agent configuration error | Reconfigure the agent correctly and try again |
| WAF.00014007 | 400 | Domain name conflict | Check that the domain name already exists in the website configuration |
| WAF.00014008 | 400 | The same domain name, but the certificate is inconsistent | Use the same certificate |
| WAF.00014009 | 404 | The interface does not exist | Check interface URL |
| WAF.00014010 | 400 | Port and protocol mismatch | Select the matching protocol and port |
| WAF.00014011 | 400 | It is forbidden to add the protection website, and the domain name is blacklisted | nothing |
| WAF.00014012 | 400 | The website has not been put on record | Filing website |
| WAF.00014013 | 400 | The domain name already has accessed waf | nothing |
| WAF.00014014 | 400 | exclusive.ip.config.error | Check exclusive IP configuration |
| WAF.00014015 | 400 | Resource is in use | nothing |
| WAF.00014016 | 400 | IP group is being shared | nothing |
| WAF.00014017 | 400 | Policy is being shared | nothing |
| WAF.00014018 | 400 | Certificate is being shared | nothing |
| WAF.00014019 | 400 | Policy is being disconnecting | nothing |
| WAF.00014020 | 404 | Certificate not found | Add the certificate resource |
| WAF.00014021 | 404 | Ip address group not found | Add an IP address group |
| WAF.00014022 | 404 | Domain name not found | Add a domain name |
| WAF.00014023 | 404 | Dedicated engine not found | Add Dedicated engine WAF instance |
| WAF.00014024 | 404 | Project id not found | Check the project ID |
| WAF.00014025 | 404 | Policy not found | Adding a defense policy |
| WAF.00014026 | 400 | Sdk config already exists | Check the SDK configuration |
| WAF.00014027 | 400 | Certificate already exists | Check the certificate file |
| WAF.00014028 | 400 | Website already exists | Check the protected domain name |
| WAF.00014029 | 400 | Current certificate already exists in target enterprise project | Check the certificate file of the target enterprise project |
| WAF.00014030 | 400 | Current policy already exists in target enterprise project | Check the protection policy of the target enterprise project |
| WAF.00014031 | 400 | Current ip address group already exists in target enterprise project | Check the IP address group of the target enterprise project |
| WAF.00015001 | 400 | Dedicated WAF instance is not available. Please check configurations | check configurations |
| WAF.00015002 | 403 | Dedicated WAF instance is currently sold out. Please change ECS flavor or wait for restock | Please change ECS flavor or wait for restock |
| WAF.00015003 | 403 | The account is not allowed to create dedicated WAF instance | Check the current account configuration |
| WAF.00015004 | 403 | The IAM agency needed for dedicated WAF instance is not ready | Check the IAM Agency Permissions |
| WAF.00015005 | 400 | Illegal ECS flavor of dedicated WAF instance | Change the ECS specifications |
| WAF.00015006 | 400 | Purchase options of Premium WAF is not configured | Check the option configuration on the Premium WAF purchase page |
| WAF.00016001 | 400 | ELB mode is not available | Check the ELB mode configuration |
| WAF.00016002 | 404 | Provided ELB not found | Check the ELB |
| WAF.00016003 | 401 | No permission to get ELB info and update ELB options | Check the user permission |
| WAF.00016004 | 403 | ELB is not eligible for WAF. Only ELBv3 supports WAF | Check the ELB Mode |
| WAF.00016005 | 403 | ELB is not eligible for WAF due to its spec. Please ensure ELB has L7 flavor | Check the ELB configuration |
| WAF.00016006 | 403 | ELB is not eligible for WAF due to its flavor. Please ensure ELB has supported L7 flavor | Check the ELB configuration |
| WAF.00016007 | 409 | ELB is only allowed to bind either dedicated WAF pool or shared WAF pool | Repeated binding is not allowed |
| WAF.00016008 | 409 | ELB is allowed to config in only one enterprise project | Repeated binding is not allowed |
| WAF.00010001 | 500 | Internal error | Contact Huawei technical support |
| WAF.00010002 | 500 | Internal error | Contact Huawei technical support |
| WAF.00010003 | 500 | Failed to create or modify CNAME | Contact Huawei technical support |
| WAF.00010004 | 500 | Failed to get OBS file download link | Contact Huawei technical support |
| WAF.00010005 | 401 | Failed to request IAM. Please check current user's IAM permissions | Please check current user's IAM permissions |
| WAF.00010006 | 401 | Failed to request IAM. Please check current user's IAM permissions | Please check current user's IAM permissions |
| WAF.00010007 | 500 | Due to security reasons, your account has been restricted from purchasing certain pay-per-use cloud service resources according to the HUAWEI CLOUD Customer Agreement. If you have any questions, contact customer service | contact customer service |
| WAF.00010008 | 500 | Insufficient account balance. Top up your account | Top up your account |
| WAF.00010009 | 500 | Failed to list enterprise project | nothing |
| WAF.00021001 | 400 | Bad request | nothing |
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
| WAF.00021022 | 400 | name duplicate | Modify the name |
| WAF.00021023 | 400 | Illegal mode | Check the service mode |
| WAF.00021024 | 400 | Illegal SDK proxy config | Check the SDK configuration |
| WAF.00021025 | 400 | Cookie with Secure/HttpOnly conflicts with HTTP client protocol | Check the configuration |
| WAF.00021026 | 400 | Duplicate rules in the condition list | Checking Rules in the Condition List |
| WAF.00021043 | 400 | Private key that does not support encryption | Use an unencrypted private key |
| WAF.00021044 | 400 | The certificate private key does not match | Use mutually matching certificates and private keys |
| WAF.00021046 | 400 | Private key format is illegal | Use a correctly formatted private key |
| WAF.00021047 | 400 | Certificate content format is illegal | Use a properly formatted certificate |
| WAF.00021048 | 400 | Certificate and private key verification failed | Use mutually matching certificates and private keys |
| WAF.00021049 | 400 | Certificate parsing failed | Use a valid certificate |
| WAF.00021050 | 400 | Private key parsing failed | Use a valid private key |
| WAF.00021051 | 400 | Certificate expiration time parsing failed | Using a certificate that includes an expiration date |
| WAF.00022001 | 404 | Resource does not exist | It is recommended to check the resource status on the console or ask for Huawei technical support |
| WAF.00022002 | 400 | Resource already exists | It is recommended to check whether the created resource already exists in the console |
| WAF.00022003 | 400 | The resource is in use | Remove the relationship between the resource and the user before deleting the resource |
| WAF.00022004 | 400 | Rule conflict | Check whether the target rule conflicts with the existing rule |
| WAF.00022005 | 403 | Insufficient resources | It is recommended to purchase the upgrade package of corresponding resources |
| WAF.00022006 | 400 | Someone else has already added this domain name, Please confirm whether the domain name belongs to you. If so, contact the service staff to help you solve it | Someone else has already added this domain name, Please confirm whether the domain name belongs to you. If so, contact the service staff to help you solve it |
| WAF.00022007 | 400 | Failed to enable protection, please access the traffic first |  please access the traffic first |
| WAF.00022008 | 404 | Policy rule not found | Check the policy rule |
| WAF.00022009 | 404 | certificate not found | Check whether the certificate resource has been added |
| WAF.00022010 | 404 | Address group not found | Add an IP address group first |
| WAF.00022011 | 404 | Policy not found | Add a protection policy first |
| WAF.00022012 | 400 | Same condition rule already exists | Check the added rule condition |
| WAF.00023001 | 400 | The policy is not bound a domain | Bind the domain name first |
| WAF.00023002 | 400 | Please set session tag on the domain setting page | Please configure the session tag on the domain first |
| WAF.00023003 | 400 | Please set user tag on the domain setting page | Please configure the user tag on the domain first |
| WAF.00020001 | 500 | Service internal exception | It is recommended to try again in five minutes |
| WAF.00020002 | 500 | System busy | It is recommended to try again in five minutes |
| WAF.00010010 | 500 | One component of WAF reports an error | Contact technical support |
| WAF.00010011 | 500 | One component of WAF reports an error | Contact technical support |
| WAF.00010012 | 500 | Build signed request failed | Contact technical support |
| WAF.00010013 | 500 | Region id not found | Contact technical support |
| WAF.00010014 | 500 | Unexpected enterprise project result | Contact technical support |
| WAF.00010015 | 500 | Process tags occurred error | Contact technical support |
| WAF.00010016 | 500 | Failed to notify CBC | Contact technical support |
| WAF.00010017 | 500 | Error occurred when update proxy config | Contact technical support |
| WAF.00010018 | 500 | Error occurred when list proxy config | Contact technical support |
| WAF.00010019 | 500 | Duplicate agency authorization | Check whether the agency authorization is duplicated |
| WAF.00010020 | 429 | Too many requests, try again later | Try again later |
| WAF.00010021 | 500 | Failed to query LTS log group data | Contact technical support |
| WAF.00010022 | 500 | The target file not found | Contact technical support |
| WAF.00010023 | 500 | Failed to send SMN message | Contact technical support |
| WAF.00011024 | 400 | The sub-resource belongs to a different region than the main resource. Operation cannot be completed. | Check the region of the resource |
| WAF.00011025 | 400 | Illegal lexicon type | Check the lexicon type |
| WAF.00011026 | 400 | A resource with the same name exists in the same project | Modify the name |
| WAF.00011027 | 400 | Illegal remark | Check the remark format |
| WAF.00011028 | 400 | Unsupported operation | N/A |
| WAF.00012014 | 403 | Unauthenticated accounts cannot place orders or enable services on demand | Complete real-name authentication |
| WAF.00012015 | 403 | Restricted or suspended accounts cannot place orders or enable services on demand | Contact customer service to remove the restriction |
| WAF.00012016 | 403 | Pay-per-use billing of cloud mode is not enabled for the project or enterprise project | Enable pay-per-use billing of cloud mode |
| WAF.00012017 | 403 | WAF does not support listing resources in some enterprise projects. Please grant the user permissions for all enterprise projects | Check the enterprise project permissions |
| WAF.00012101 | 401 | EVS permission denied | Check the EVS permissions |
| WAF.000130020 | 403 | Forbidden to subscribe, current host num exceeds purchased specification quota | Purchase expansion package or upgrade specification |
| WAF.00013015 | 403 | BotM does not support for shared policy | N/A |
| WAF.00013016 | 403 | Forbidden to update BotM rule, current policy has not copied BotM rules | Copy BotM rules first |
| WAF.00013017 | 400 | When Compliance Authentication Is Configured, the Client Protocol Cannot Be Set to HTTP | Change the client protocol to HTTPS |
| WAF.00013018 | 403 | Policies with intelligent rate limiting rules enabled cannot be shared | N/A |
| WAF.00013019 | 403 | BotM does not support data export | N/A |
| WAF.00013021 | 403 | NEXUS does not support for shared policy | N/A |
| WAF.00013022 | 403 | ELB domain binding quota exceeded | Purchase expansion package or upgrade specification |
| WAF.00013023 | 403 | The account balance is insufficient | Top up your account |
| WAF.00013024 | 403 | Insufficient dedicated IP resources in the current region. Try again later or select another region. | Try again later or select another region |
| WAF.00014032 | 404 | Lexicon not found | Check whether the lexicon exists |
| WAF.00014033 | 400 | The CNAME record of the hostname has not yet been updated. Please update the CNAME record and try again | Update the CNAME record |
| WAF.00014034 | 400 | Lexicon already bound to rules | N/A |
| WAF.00015010 | 400 | The action requested of dedicated WAF instance is not supported | Check the operation type |
| WAF.00015011 | 400 | The ECS flavor is not supported. Please change ECS flavor | Change the ECS flavor |
| WAF.00015011 | 400 | The site WAF instance is already exists | N/A |
| WAF.00015012 | 400 | The premium WAF pool is not support create instance | Change the WAF pool |
| WAF.00015013 | 400 | VPC id mismatch error | Check the VPC configuration |
| WAF.00015014 | 400 | Pool id not exists | Check the WAF pool ID |
| WAF.00015015 | 400 | Anti affinity not supported | N/A |
| WAF.00015016 | 400 | Multi security group not supported | N/A |
| WAF.00015017 | 400 | The MAF instance is only. Please delete maf cluster | Delete the MAF cluster |
| WAF.00015018 | 400 | MAF instance is not allowed to bind instance group | N/A |
| WAF.00015019 | 400 | The number of request parameters exceeds the limit | Reduce the number of request parameters |
| WAF.00016009 | 404 | Listener not found | Check the listener |
| WAF.00016010 | 409 | ELB is in use. It cannot be associated with WAF instances in the current project | Use an unoccupied ELB |
| WAF.00017001 | 400 | Lexicon ID illegal | Check the lexicon ID |
| WAF.00017002 | 400 | Lexicon ID not exist | Check whether the lexicon ID exists |
| WAF.00017003 | 500 | Interface invoke failed | Contact technical support |
| WAF.00017004 | 500 | Failed to connect to AI Guard manager | Contact technical support |
| WAF.00017005 | 500 | Failed to request AI Guard manager | Contact technical support |
| WAF.00017006 | 500 | AI Guard manager request timed out | Try again later |
| WAF.00017007 | 500 | AI Guard manager internal error | Contact technical support |
| WAF.00017008 | 500 | Failed to query PII categories | Contact technical support |
| WAF.00020401 | 401 | Permission denied | Check the account permissions |
| WAF.00021021 | 400 | The parameter exceeds the limit | Check the parameter count |
| WAF.00021024 | 400 | Illegal packet rate rule | Check the packet rate rule |
| WAF.00021027 | 400 | Before enabling BOT management function, Please disable the JS script anti-crawler and third-party anti-crawler functions | Check the anti-crawler function switch status |
| WAF.00021027 | 400 | Before enabling BOT management function, Please disable the JS script anti-crawler function | Check the anti-crawler function switch status |
| WAF.00021027 | 400 | Before enabling BOT management function, Please disable the third-party anti-crawler function | Check the anti-crawler function switch status |
| WAF.00021027 | 400 | Before enabling the JS script anti-crawler function, Please disable the BOT management function | Check the anti-crawler function switch status |
| WAF.00021027 | 400 | Before enabling the third-party anti-crawler, Please disable the BOT management function | Check the anti-crawler function switch status |
| WAF.00021028 | 400 | Illegal Layer-4 protection policy | Check the L4 protection policy configuration |
| WAF.00021029 | 400 | Repeated Layer-4 protection policy | Check whether the same policy already exists |
| WAF.00021030 | 400 | Duplicate content in one rule of the condition list | Check whether the condition content is duplicated |
| WAF.00021031 | 400 | Illegal content in the condition list | Check the condition content |
| WAF.00021040 | 400 | Invalid node config | Check the node configuration |
| WAF.00021041 | 400 | Duplicate geo condition exists | Check whether the geo condition is duplicated |
| WAF.00021042 | 400 | Illegal op | Check the operator |
| WAF.00021045 | 400 | Illegal lexicon type | Check the lexicon type |
| WAF.00022013 | 400 | An identical attack penalty rule already exists | Check whether the same rule already exists |
| WAF.00022014 | 400 | Attack penalty rule not found | Check whether the rule exists |
| WAF.00022015 | 403 | The number of IPs applying the rule exceeds the quota limit of the enterprise project to which the address group belongs. Please check whether the address group and the applied rules are in the same enterprise project. If they are not in the same enterprise project, you can copy the address group to the enterprise project to which the rule belongs through the copy function of the shared address group. If the above situation does not exist, please purchase expansion package or upgrade specification. | Purchase expansion package or upgrade specification |
| WAF.00023004 | 400 | Please set the header tag on the domain settings page | Configure the header tag on the domain settings page |

