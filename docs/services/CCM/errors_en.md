# CCM (CCM) Error Codes

This file is the model error code table for all operations of the service CCM. The "Common Error Codes" section of each operation document references this file.

| Error Code | HTTP Status | Description | Solution |
| --- | --- | --- | --- |
| PCA.00020001 |  | Incorrect parameter. | Please confirm whether the input parameters are correct. |
| PCA.00020101 |  | Incorrect certificate distinguished name. | Please confirm whether all fields in the parameter distinguished_name meet the requirements. |
| PCA.00020102 |  | Invalid key algorithm. Only RSA2048, RSA4096, EC256, and EC384 are supported. | Please confirm whether the key algorithm input is correct. |
| PCA.00020103 |  | Invalid signature hash algorithm. Only SHA256, SHA384, and SHA512 are supported. | Please confirm whether the entered signature hash algorithm is correct. |
| PCA.00020109 |  | Invalid validity period type or value. Only year, month, or day supported. | Please confirm whether the validity period type and value entered are correct. |
| PCA.00020110 |  | Incorrect domain name. | Please confirm that the length of the entered domain name is in the range of [1,64] and conforms to the domain name rules. |
| PCA.00020111 |  | Invalid IP. Enter an IPv4 address. | Please confirm that the IP address conforms to IPv4 rules. |
| PCA.00020112 |  | Invalid alternative name type of the certificate subject. Enter an IP or DNS. | Please confirm that the type is IP or DNS. |
| PCA.00020201 |  | Invalid CA ID. Valid CA IDs use a hexadecimal xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx format. | Please enter the correct CA certificate ID. |
| PCA.00020202 |  | Invalid CA type. Only root CA and subordinate CA are supported. | Invalid CA type. Only root CA and subordinate CA are supported. |
| PCA.00020203 |  | Invalid CA path length. The value range is [0, 6]. | Please confirm whether the length of the entered CA path is correct. The value range of the CA path is [0,6]. |
| PCA.00020204 |  | Invalid CRL configuration. | Please check whether the entered certificate revocation list configuration is correct, including the OBS bucket name, CRL file name and the value range of the update cycle [7,30]. |
| PCA.00020301 |  | Invalid certificate ID. Valid certificate IDs use a hexadecimal xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx format. | Please enter the correct certificate ID. |
| PCA.00020401 |  | Incorrect certificate signature request. | Please check that the certificate signing request is correct. |
| PCA.00020402 |  | Incorrect certificate. Please contact technical support. | Please contact technical support. |
| PCA.00020403 |  | Incorrect certificate chain. | Please confirm that the certificate chain entered meets the requirements:
1. The format should be correct. When requesting through API, you need to use "\n" or "\r\n" instead of line feed;
2. The certificate chain should be complete. Some intermediate CA certificates cannot be missing. The order is: intermediate CA >... > Root ca. |
| PCA.00020404 |  | Invalid status. The current support status is PENDING, ACTIVED, DISABLED, DELETED, and EXPIRED. | Please enter a valid status value. The currently supported status values are: PENDING, ACTIVED, DISABLED, DELETED, EXPIRED. |
| PCA.00010001 |  | Incorrect X-Auth-Token in the request header. | Please check:
1. Check whether the token is obtained according to the interface provided by the Identity and Access Management(IAM);
2. Check whether the token has expired.
If the problem is not solved after checking the above conditions, please contact technical support. |
| PCA.00010002 |  | Account frozen. Please contact technical support. | Please contact technical support. |
| PCA.00010003 |  | Access denied. Real-name authentication failed or account in arrears. | Please confirm whether the account has been authenticated by real name and whether it is in arrears. If it is still not resolved, please contact technical support. |
| PCA.00010004 |  | Insufficient permissions. Contact administrator. | Please contact the account administrator to confirm the account permissions. If the problem is still not resolved, please contact technical support. |
| PCA.00000101 |  | Access Denied. No permissions granted for this OBT. | Please apply for public beta permission. |
| PCA.00030001 |  | CA or certificate quantity exceeds quota. | Please check whether the number of CAs that have been created or the number of certificates that have been applied for has reached the maximum value. If you need to increase the quota, please contact technical support. |
| PCA.00030201 |  | Operation not allowed in the current status. | There are restrictions on the operations that the CA or certificate is allowed to perform in different states, please check the conditions of the operations:
1. Disable CA: CA status must be in "ACTIVED" or "EXPIRED" status;
2. Enable CA: CA status must be in "DISABLED" status;
3. Delete CA: CA status must be in "PENDING" or "DISABLED" status;
4. Restore CA: CA status needs to be in "DELETED" status;
5. Export the CSR of the CA: the CA status needs to be in the "PENDING" state;
6. Export CA certificate: CA status needs to be in "ACTIVED" or "EXPIRED" status;
7. Activate CA: The CA status needs to be in the "PENDING" state;
8. Applying for a certificate: The issuing CA status needs to be in the "ACTIVED" status;
9. Export certificate: The certificate status needs to be in the "ISSUED" status.
If the problem is not resolved after checking the operating conditions, please contact technical support. |
| PCA.00030202 |  | CA or certificate frozen. Contact administrator. | Please contact technical support. |
| PCA.00030301 |  | Certificate public key and private key does not match. | If this error message appears when importing a CA certificate, please check whether the CSR of the generated certificate is derived from the CA. |
| PCA.00030102 |  | CA or certificate is not found. | Please confirm that the CA or certificate already exists. |
| PCA.00030103 |  | Issuer CA is not found | Please confirm that the specified issuing CA has been created and the status is "ACTIVED". |
| PCA.00000001 |  | Unknown error. Please contact technical support. | Please contact technical support. |
| PCA.00000002 |  | Parameter processing failed. Please contact technical support. | Please contact technical support. |
| PCA.00000003 |  | Certificate processing failed. Please contact technical support. | Please contact technical support. |
| PCA.00000004 |  | Key processing failed. Please contact technical support. | Please contact technical support. |
| PCA.00000005 |  | Authentication failed. Please contact technical support. | Please contact technical support. |
| PCA.00000006 |  | Obtaining OBS buckets failed. Please contact technical support. | Please contact technical support. |

