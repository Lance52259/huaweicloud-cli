# CDN (CDN) Error Codes

This file is the model error code table for all operations of the service CDN. The "Common Error Codes" section of each operation document references this file.

| Error Code | HTTP Status | Description | Solution |
| --- | --- | --- | --- |
| CDN.0000 |  | Internal system error. | Submit a service ticket. |
| CDN.0001 |  | Incorrect parameter format or missing parameter. | Correct or complete the parameter. Refer to the API Reference. |
| CDN.0002 |  | Authentication failed. | Correct or complete the authentication information. |
| CDN.0003 |  | The object does not exist. | Check for the object. |
| CDN.0004 |  | Insufficient permissions. | Obtain the required permissions, or submit a service ticket. |
| CDN.0005 |  | There are too many acceleration domain names. | Remove unused names or submit a service ticket to increase the limit. |
| CDN.0016 |  | Service type is not support. | Enter a correct service type. |
| CDN.0015 |  | Service area not supported. |  |
| CDN.0019 |  | Operation not allowed. |  |
| CDN.0020 |  | You are not permitted to perform operations on the enterprise project. | Obtain the required permissions for the enterprise project. |
| CDN.0021 |  | You are not permitted to perform this operation. | Obtain the required permissions. |
| CDN.0101 |  | The acceleration domain name has already been added. | Submit a service ticket. |
| CDN.0102 |  | The acceleration domain name failed the review. | Obtain a license from the Ministry of Industry and Information Technology for the domain name. |
| CDN.0103 |  | The origin server failed the review. | Obtain a license from the Ministry of Industry and Information Technology for the origin server domain name. |
| CDN.0104 |  | There are too many acceleration domain names. | Submit a service ticket to increase the limit. |
| CDN.0105 |  | The acceleration domain name does not exist. | Check whether the domain name is correct. If it is, submit a service ticket. |
| CDN.0106 |  | This operation cannot be performed on the domain name in the current state. | Check the domain name status to eliminate possible causes. For example, only enabled domain names can be disabled. |
| CDN.0107 |  | The retrieval host failed the review. | Obtain a license from the Ministry of Industry and Information Technology for the retrieval host domain name. |
| CDN.0108 |  | The domain name does not belong to this account. | Check whether the domain name is correct. If it is, submit a service ticket. |
| CDN.0109 |  | The domain names of the origin server and acceleration domain name cannot be the same. | Change the acceleration domain name. |
| CDN.0110 |  | There are too many URLs. | Submit a service ticket to increase the URL limit for cache refreshing and preheating. |
| CDN.0114 |  | CDN is not enabled. | Go to the CDN console, select a billing option, and enable CDN. |
| CDN.0115 |  | The domain name is banned. | Submit a service ticket for unbanning the domain name. |
| CDN.0116 |  | The domain name is locked. | Submit a service ticket for unlocking the domain name. |
| CDN.0117 |  | The origin server address cannot be an IP address when the origin server domain name is used as the retrieval host. | Change the origin server address. |
| CDN.0120 |  | The domain name has been added by another user. | Submit a service ticket. |
| CDN.0121 |  | The IP address cannot be an intranet IP address. | Change the IP address. |
| CDN.0126 |  | The domain name cannot be deleted. | Check the domain name status. Domain names can be deleted only when they are disabled, fail the review, or fail to be configured or synchronized. |
| CDN.0127 |  | Invalid domain name. | Enter a valid domain name. |
| CDN.0128 |  | Invalid service type. | Enter a valid service type. Refer to the API Reference. |
| CDN.0129 |  | Invalid origin server type. | Enter a valid origin server type. Refer to the API Reference. |
| CDN.0130 |  | There are too many origin server IP addresses. | Keep the number of entered IP addresses under the limit. |
| CDN.0131 |  | There are too many origin server domain names. | Keep the number of entered origin server domain names under the limit. |
| CDN.0132 |  | Invalid retrieval host type. | Enter a valid retrieval host type. Refer to the API Reference. |
| CDN.0133 |  | Invalid retrieval host. | Enter a valid retrieval host. Refer to the API Reference. |
| CDN.0134 |  | The priority weight of the cache rule must be a valid integer. | Enter an integer from 1 to 100. |
| CDN.0135 |  | Invalid cache rule type. | Enter a valid cache rule type. Refer to the API Reference. |
| CDN.0136 |  | Invalid time span. | Specify a time span from 0 to 365 days. |
| CDN.0137 |  | Invalid cache rule. | Enter a valid cache rule. Refer to the API Reference. |
| CDN.0138 |  | Invalid referer type. | Enter a valid referer type. Refer to the API Reference. |
| CDN.0139 |  | The number of domain names in the referer list must range from 1 to 100. | Enter 1 to 100 domain names. |
| CDN.0141 |  | The domain name is not licensed. | Obtain a license from the Ministry of Industry and Information Technology for the domain name. |
| CDN.0142 |  | HTTPS is not supported. |  |
| CDN.0143 |  | The ownership of the wildcard domain name is not verified. | Ensure that the domain name is not in conflict with an existing domain name, or submit a service ticket. |
| CDN.0145 |  | This operation only works on an enabled domain name. | Ensure that the domain name is enabled. |
| CDN.0147 |  | The retrieval host cannot be modified when an OBS bucket is used as the origin server. |  |
| CDN.0148 |  | A standby origin server cannot be added when an OBS bucket is used as the origin server. |  |
| CDN.0149 |  | Primary domain name of a shared cache group cannot be deleted. |  |
| CDN.0156 |  | The origin server is invalid. | Replace the valid origin server. |
| CDN.0163 |  | The domain has special config. | Please contact CDN operators to change. |
| CDN.0201 |  | Incorrect domain name. | The acceleration domain name is invalid or does not exist. Refresh the page and check for the domain name in the domain name list. If the fault persists, submit a service ticket. |
| CDN.0202 |  | Incorrect start time and end time. | Check the times. For example, check whether the query time span is too long, the start time is later than the end time, or an entered time is a negative number. Refer to API Reference. |
| CDN.0203 |  | Incorrect sampling interval. | Check whether the sampling interval is within the limit. |
| CDN.0401 |  | Failed to delete the certificate. | Submit a service ticket. |
| CDN.0402 |  | The certificate or key cannot be empty. | Enter a certificate or key. |
| CDN.0403 |  | The certificate format must be PEM. | Check the certificate format. |
| CDN.0404 |  | The key format must be PEM. | Check the key format. |
| CDN.0405 |  | The certificate does not match the private key. | Check the certificate and the private key. |
| CDN.0406 |  | The certificate does not match the domain name. | Check the certificate and the domain name. |
| CDN.0407 |  | Incorrect certificate. | Submit a service ticket. |
| CDN.0408 |  | The certificate has expired. | Update the certificate in the certificate chain. |
| CDN.0409 |  | The certificate will expire in 24 hours. | Update the certificate in the certificate chain. |
| CDN.0410 |  | The certificate chain is incomplete. | Supplement the certificate chain as required. |
| CDN.0411 |  | Incorrect certificate status. | Submit a service ticket. |
| CDN.0412 |  | The certificate body or private key is too long. | Check the supported length of the certificate body or private key. Refer to the CDN documentation. |
| CDN.0413 |  | The certificate has not taken effect. | Submit a service ticket. |
| CDN.0414 |  | The private key of the certificate is incorrect. | Submit a service ticket. |
| CDN.00010177 |  | Your account has not completed real-name authentication. | Complete real-name authentication and add the domain name again. |
| CDN.00010178 |  | Domain name restricted. | Submit a service ticket. |
| CDN.00010179 |  | Incorrect origin server. | Wildcard domain names cannot be used as origin servers. Change the origin server domain name and try again. |
| CDN.00010180 |  | Incorrect origin server. | You have added a wildcard domain name as the acceleration domain name. Its subdomain names cannot be used as origin servers. Change the origin server domain name and try again. |
| CDN.00010181 |  | Incorrect enterprise project. | Check whether you have enabled the enterprise project function for this account. |
| CDN.00010182 |  | Domain name is not in this enterprise project. | Check the enterprise project to which the domain name belongs and try again. |
| CDN.00010183 |  | Primary domain name of a shared configuration group cannot be deleted. | Check the enterprise project to which the domain name belongs and try again. |
| CDN.00010185 |  | Verify domain name ownership failed. |  |
| CDN.00010198 |  | The account does not have permissions to access SCM. | The SCM agency is not enabled for this account. Enable it and try again. |

