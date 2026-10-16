# SCM (SCM) Error Codes

This file is the model error code table for all operations of the service SCM. The "Common Error Codes" section of each operation document references this file.

| Error Code | HTTP Status | Description | Solution |
| --- | --- | --- | --- |
| SCM.0005 |  | Incorrect request parameter | Enter a valid request parameter. |
| SCM.0008 |  | Abnormal certificate ID | Enter a correct certificate ID. |
| SCM.0009 |  | Failed to upload the certificate. No domain name is bound to the certificate. | Associate the domain name with the certificate before uploading. |
| SCM.0010 |  | The type or the current status of the certificate does not support this operation. | Enter a certificate type or a certificate status that supports this operation. |
| SCM.0012 |  | The uploaded private key failed to be resolved. Ensure that the uploaded certificate has been issued. | Enter a valid certificate private key. |
| SCM.0013 |  | The uploaded certificate chain failed to be resolved. Ensure that the uploaded certificate has been issued. | Enter a correct certificate chain. |
| SCM.0014 |  | The uploaded certificate does not match the uploaded private key. | Upload a valid certificate and private key. |
| SCM.0015 |  | The number or format of the domains you entered is not in accordance with requirements of your certificate. | Upload a single-domain or multiple-domain certificate. |
| SCM.0020 |  | Incorrect cert ID. | Upload a valid certificate ID. |
| SCM.0030 |  | Unsupported push service error | Enter a correct service name to which the certificate is pushed. |
| SCM.0031 |  | Parse certificate error. | Upload a correct certificate. |
| SCM.0032 |  | Invalid certificate name. | Enter a valid certificate name. |
| SCM.0059 |  | No certificate private key found. | Contact the customer service. |
| SCM.0069 |  | No projects found. | Select a valid project. |
| SCM.0070 |  | The format of the domain bound to the certificate is incorrect. | Upload a valid certificate. |
| SCM.0201 |  | Failed to push to ELB. Eerror message returned. | Contact the customer service. |
| SCM.0202 |  | Insufficient ELB permissions | Configure required ELB permissions. |
| SCM.0203 |  | Failed to push to ELB. | Contact the customer service. |
| SCM.0211 |  | Failed to push to CDN. Error message returned. | Contact the customer service. |
| SCM.0212 |  | Insufficient CDN permissions | Configure required CDN permissions. |
| SCM.0221 |  | Failed to push to WAF. Eerror message returned. | Contact the customer service. |
| SCM.0222 |  | WAF permission denied | Configure required WAF permissions. |
| SCM.1000 |  | The token of the request fails to be authenticated | Enter a correct token. |
| SCM.1004 |  | Failed to apply for OBT. | Apply for OBT. |
| SCM.1009 |  | The account is restricted | Contact the administrator for unfreezing. |
| SCM.1010 |  | The account is frozen | Contact the administrator for unfreezing. |
| SCM.4002 |  | You do not have permission to perform this operation. | Contact the administrator to obtain the permission. |
| SCM.0002 |  | Incorrect tenant ID or domain ID | Ensure that the projectId that matches the projectId in X-Auth-Token. |
| SCM.0007 |  | Failed to download the certificate. | Contact the customer service. |
| SCM.0037 |  | Failed to encrypt the certificate. | Contact the customer service. |
| SCM.0038 |  | Failed to decrypt the certificate. | Contact the customer service. |
| SCM.0213 |  | CDN push failed | Contact the customer service. |
| SCM.0223 |  | WAF push failed | Contact the customer service. |
| SCM.4001 |  | Failed to obtain fine-grained permission. | Contact the customer service. |
| SCM.0085 |  | Required param phone is null or empty. | Please enter nonNull filed. |
| SCM.0086 |  | Required param email is null or empty. | Please enter nonNull filed. |
| SCM.0083 |  | Required param first_name is null or empty. | Please enter nonNull filed. |
| SCM.0081 |  | Required param cert_info is null or empty. | Please enter nonNull filed. |
| SCM.0082 |  | Invalid validity_period, should be 12. | Please enter valid filed. |
| SCM.0080 |  | Required param cert_info is null or empty. | Please enter nonNull filed. |
| SCM.0402 |  | Encrypt cert content or private key is null. | Please contact technical support. |
| SCM.0006 |  | Fail to parse certificate | Please upload the issued certificate. |
| SCM.0401 |  | Gm cert is not support to be pushed. | Please contact technical support. |
| SCM.0003 |  | User information is not according with information of cert Owner | Please operate your own certificate. |
| SCM.0004 |  | Fail to request from ca | Please contact technical support. |
| SCM.0001 |  | Service is not open | Please contact technical support. |
| SCM.0087 |  | Request cert failed. | Please contact technical support. |
| SCM.0097 |  | Encode next token failed. | Please contact technical support. |
| SCM.0094 |  | Resource not found. | Please contact technical support. |
| SCM.0095 |  | Run RmsApiController failed. | Please contact technical support. |
| SCM.0092 |  | Decrypt jwt token failed. | Please contact technical support. |
| SCM.0093 |  | Invalid jwt token. | Please contact technical support. |
| SCM.0091 |  | Connect jwt server failed. | Please contact technical support. |
| SCM.0016 |  | Failed to order. | Please contact technical support. |
| SCM.0017 |  | product wrong. | Please contact technical support. |
| SCM.0098 |  | Decode next token failed. | Please contact technical support. |
| SCM.0099 |  | Invalid domain id. | Please enter valid domain id. |
| SCM.0011 |  | The max number of free certificates for the current user has been reached, and you cannot continue to purchase free certificates. | Please dont add further certificates. |
| SCM.0019 |  | CSB response error. | Please contact technical support. |
| SCM.0063 |  | Duplicate domain error. | Please enter unique domain. |
| SCM.0064 |  | The order is executing. | Please do not place repeated orders. |
| SCM.0061 |  | Region parameter error. | Please enter right region. |
| SCM.0062 |  | DNS query fail. | Please contact technical support. |
| SCM.0060 |  | Order number error. | Please enter right order number. |
| SCM.0501 |  | The parameter cannot be null or the parameter is wrong. Currently only supports: | Only Support WAF/ELB. |
| SCM.0104 |  | This region is not support. | Please do not operate unsupported region. |
| SCM.0105 |  | The cert has associated the auto deployed resources. | Contact the customer service. |
| SCM.0225 |  | Insufficient WAF quota. | Contact the customer service. |
| SCM.0102 |  | This resource has been open to auto deploy. | Please do not repeat the operation. |
| SCM.0224 |  | WAF does not support this region. | Please choose other supported region. |
| SCM.0103 |  | This resource is not exist. | Please do not operate resource that do not exist. |
| SCM.0067 |  | Sans changed. | Please enter correct sans. |
| SCM.0100 |  | UnKnown error. | Please contact technical support. |
| SCM.0068 |  | Unsupported region. | Please contact technical support. |
| SCM.0101 |  | The cert not support to auto deploy. | Contact the customer service. |
| SCM.0065 |  | File size exceeds limit. | Please enter the correct size file. |
| SCM.0066 |  | Current domain type not allowed to operate. | Contact the customer service. |
| SCM.0508 |  | Parameter error, the following certificates do not support querying deployed resources | Please enter valid cert. |
| SCM.0507 |  | The list parameter cannot have duplicate elements, parameter name:{0} | Please enter unique parameter. |
| SCM.0506 |  | There is no corresponding certificate ID under the tenant | Please contact technical support. |
| SCM.0108 |  | Domain format is invalid. | Please enter right domain. |
| SCM.0505 |  | Parameter error, parameter is null or its list size is out of range | Please enter list with length less than 51 and more than 0 |
| SCM.0504 |  | Service internal error, please contact technical support. | Please contact technical support. |
| SCM.0109 |  | Cert chain length must be more than 1. | Please contact technical support. |
| SCM.0106 |  | The resource domain is not equals the cert. | Please enter right domain. |
| SCM.0502 |  | The certificate ID list cannot be empty. | Please enter nonNull certificate ID list. |
| SCM.0074 |  | Cert is not renewal paid. | Please contact technical support. |
| SCM.0075 |  | Invalid region id. | Please enter valid region id. |
| SCM.0072 |  | SCM does not support this status. | Please contact technical support. |
| SCM.0073 |  | Help content format error. | Please enter right content. |
| SCM.0071 |  | SCM does not support this resourceType. | Please contact technical support. |
| SCM.0079 |  | Subject of CaCert not match issuer of Cert. | Please contact technical support. |
| SCM.0076 |  | DIGICERT DV basic not support to renew. | Contact the customer service. |
| SCM.0040 |  | The max number of free certificates for the current user has been reached, and you cannot continue to purchase free certificates. | Please stop buying free cert. |
| SCM.0204 |  | ELB does not support this region. | Please choose other supported region. |
| SCM.0049 |  | Cert brand error. | Please enter cert brand. |
| SCM.0324 |  | Calculate digest failure. | Please contact technical support. |
| SCM.0323 |  | Invalid tag parameter. | Please enter valid parameter. |
| SCM.0322 |  | Invalid user token, user role don't contain op_service. | Contact the customer service. |
| SCM.0321 |  | Invalid param sys_tags. | Please enter valid parameter. |
| SCM.0044 |  | Permission denied,please obtain {0} permission. | Please obtain permission first. |
| SCM.1019 |  | The user role has no permission to access the interface. | Please contact technical support. |
| SCM.0052 |  | Cert effective time error. | Please enter correct cert. |
| SCM.0050 |  | Cert type error. | Please enter correct cert type. |
| SCM.0051 |  | Domain type error. | Please enter correct domain type. |
| SCM.0303 |  | Match tag invalid. | Please add valid tag. |
| SCM.0027 |  | Have no revoke reason. | Please input revoke reason. |
| SCM.0302 |  | Tag quota is upper limit. | Please dont add tag. |
| SCM.0028 |  | Push cert error | Please contact technical support. |
| SCM.0301 |  | Tag is not found. | Contact the customer service. |
| SCM.0025 |  | Exceed the limit. | The certificate exceeds the re-sign period. |
| SCM.0026 |  | Revoke cert error. | Please contact technical support. |
| SCM.0023 |  | Modify key format error. | Please input nonNull key. |
| SCM.0024 |  | Modify value format error. | Please input nonNull value. |
| SCM.0309 |  | Tag value length is invalid. | Please enter tag value with valid length. |
| SCM.0306 |  | Tag key is invalid. | Please enter valid tag key. |
| SCM.0305 |  | Tag value is invalid. | Please enter valid tag value. |
| SCM.0304 |  | Field action is error. | Contact the customer service. |
| SCM.0314 |  | Match resourceId invalid. | Contact the customer service. |
| SCM.0039 |  | The updated quota value must be greater than the currently used quota. | Please input correct quota value. |
| SCM.0313 |  | Tag list is invalid. | Please enter valid tag list. |
| SCM.0036 |  | Domain number not match product. | Please enter the correct number of domain names. |
| SCM.0312 |  | Tag value list is invalid. | Please enter valid tag value list. |
| SCM.0311 |  | Tag key list is invalid. | Please enter valid tag key list. |
| SCM.0310 |  | Tag key length is invalid. | Please enter tag key with valid length. |
| SCM.0034 |  | Csr parse error. | Enter a valid csr. |
| SCM.0035 |  | Csr domain not match input domain. | Keep the domain names the same. |
| SCM.0033 |  | Csr not bind domain. | Enter a valid csr with domain. |
| SCM.0319 |  | Tag offset invalid. | Please enter valid parameter. |

