# STS (STS) Error Codes

This file is the model error code table for all operations of the service STS. The "Common Error Codes" section of each operation document references this file.

| Error Code | HTTP Status | Description | Solution |
| --- | --- | --- | --- |
| STS5.1001 |  | No permission, request denied | Check the user authorization. |
| STS5.1008 |  | Too many requests. | Reduce your request frequency. |
| STS5.1102 |  | The duration in the request exceeds the configurable maximum session duration. | Please configure the request session duration within 3600 seconds. |
| STS5.1301 |  | the encoded message is malformed or invalid. | Please pass in correctly encoded message. |
| STS5.1901 |  | the IDP provider account does not match the agency account | Please provide the correct IDP and trust agency information |
| STS5.1902 |  | the SAML provider URN not found | Please provide the correct SAML identity provider URN |
| STS5.1903 |  | the SAML metadata is invalid | Please provide the correct SAML metadata when creating the SAML identity provider |
| STS5.1904 |  | the SAML assertion is invalid | Please check the SAML assertion based on the returned err_msg |
| STS5.1905 |  | the number of session managed policy ids exceeds the limit | Please check whether the total number of SessionPolicyIds in the SAML assertion and policy_ids in the request parameters exceeds 20 |
| STS5.1906 |  | the SAML assertion is required encrypted | Please provide the encrypted SAML assertion |
| STS5.1907 |  | the trust agency in the SAML assertion is invalid | Please check whether the Agency in the SAML assertion matches the request |
| STS5.2001 |  | invalid OIDC ID token | Please check the OIDC token based on the returned err_msg |
| STS5.2002 |  | OIDC provider URN not found | Please provide the correct OIDC identity provider URN |
| STS5.2003 |  | invalid account id | Please verify the request or contact technical support |
| STS5.2004 |  | the cert chain from jwks_uri is invalid | Please ensure your jwks_uri is correct and accessible |
| STS5.2005 |  | the thumbprint from jwks is inconsistent with the OIDC provider's thumbprint | Please ensure your jwks_uri certificate thumbprint matches the thumbprint in the identity provider details |
| STS5.2006 |  | unsupported account type | Please check your account information, currently only users of HUAWEI CLOUD China site and International site are supported |
| STS5.2007 |  | the jwk set is invalid | Please check your jwk set content based on the returned err_msg |
| STS5.2008 |  | connection error | Please ensure your well-known URI and jwks_uri are correct and accessible |

