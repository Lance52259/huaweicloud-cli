# KMS (KMS) Error Codes

This file is the model error code table for all operations of the service KMS. The "Common Error Codes" section of each operation document references this file.

| Error Code | HTTP Status | Description | Solution |
| --- | --- | --- | --- |
| KMS.0100 |  | Get-status error. | Contact technical support. |
| KMS.0101 |  | KMS error. | Try again later or contact customer service. |
| KMS.0102 |  | Abnormal KMS I/O. | Try again later or contact customer service. |
| KMS.0103 |  | A system exception occurred. Contact technical support. | Contact technical support. |
| KMS.0104 |  | A system exception occurred. Contact technical support. | Contact technical support. |
| KMS.0105 |  | A system exception occurred. Contact technical support. | Contact technical support. |
| KMS.0106 |  | It is replica service, readonly api allowed. | Only read-only operations are allowed for the replica service. |
| KMS.1404 |  | This region is not the original region of the key, and it is not allowed to import-key-material. | This region is not the original region of the key, and it is not allowed to import-key-material. |
| KMS.0201 |  | Invalid request URL. | Enter a valid URL. |
| KMS.0202 |  | Invalid JSON format of the request message. | Enter a valid message. |
| KMS.0203 |  | Request message too long. | Enter a valid message. |
| KMS.0204 |  | Parameters missing in the request message. | Enter a valid message. |
| KMS.0205 |  | Invalid key ID. | Enter a valid key ID. |
| KMS.0206 |  | Invalid sequence number. | Enter a valid sequence number. |
| KMS.0207 |  | The key does not exist. | Choose a valid key or create a key. |
| KMS.0208 |  | Invalid value of value encryption_context. | Enter a valid value of encryption_context. |
| KMS.0209 |  | The key has been disabled. | Enable the key. |
| KMS.0210 |  | The key is in Scheduled deletion state and cannot be used. | Enable the key. |
| KMS.0211 |  | Cannot perform this operation on Default Master Keys. | Perform this operation on a common CMK. |
| KMS.0212 |  | Invalid resource type. | Enter a valid resource type. |
| KMS.0214 |  | The request format is invalid. | Enter a valid request format. |
| KMS.0215 |  | Request method not supported. | Enter a valid request method. |
| KMS.0301 |  | Invalid or null X-Auth-Token. | Obtain the token again and ensure the token string is complete. |
| KMS.0302 |  | Invalid X-Auth-Token. | Obtain the token again and ensure the token string is complete. |
| KMS.0303 |  | X-Auth-Token expired. | Obtain the token again and ensure the token string is complete. |
| KMS.0304 |  | X-Auth-Token contains the OBT tag and cannot be used to access services. | Obtain the token again and ensure the token string is complete. |
| KMS.0305 |  | Invalid X-Auth-Token project name. | Obtain the token again and ensure the token string is complete. |
| KMS.0306 |  | No access permissions. | Contact the administrator to grant required permissions. |
| KMS.0307 |  | No access permissions. | Contact the administrator to grant required permissions. |
| KMS.0308 |  | Invalid parameter. | Enter valid parameters. |
| KMS.0309 |  | External keys required. | Use an imported key. |
| KMS.0310 |  | The key is not in Pending import state. | Ensure the key is in Pending import state. |
| KMS.0311 |  | Failed to decrypt data using the RSA private key. | Ensure the input ciphertext is correct and try again, or contact customer service. |
| KMS.0312 |  | External keys cannot be rotated. | Use a common CMK. |
| KMS.0313 |  | Key rotation is not enabled. | Enable key rotation. |
| KMS.0314 |  | Real-name authentication is required to access the API. | Complete real-name authentication and try again. |
| KMS.0315 |  | Invalid partition_id. | Enter a valid partition_id. |
| KMS.0316 |  | No exist partition_id. | Enter a partition_id. |
| KMS.0317 |  | The cmk partition is not enabled. | Enter a enabled partition_id. |
| KMS.0318 |  | Partition name has exist. | Enter a valid partition_id. |
| KMS.0319 |  | Rotation not supported in the current KMS version. | Contact customer service. |
| KMS.0320 |  | Resource frozen. | Renew the resource and try again. |
| KMS.0321 |  | URIs in URL and X-Auth-Token do not match. | Ensure the URI in the URL matches that in X-Auth-Token. |
| KMS.0322 |  | The user has no permission to access the partition. | Configure the permission and try again. |
| KMS.0323 |  | Failed to obtain the partition of the key. | Try again later or contact customer service. |
| KMS.0324 |  | RSA keys cannot be rotated. | Use a common CMK. |
| KMS.0325 |  | The asymmetric key is not support this operation. | Try again with symmetric key. |
| KMS.0326 |  | No access permissions. | Contact the administrator to grant required permissions. |
| KMS.0327 |  | Failed to obtain user permissions. | Contact the administrator to grant required permissions. |
| KMS.0328 |  | KMS has been frozen. Renew it and try again. | Renew the service and try again. |
| KMS.0329 |  | Hash algorithm does not match the digest length. | Enter valid parameters or contact customer service. |
| KMS.0330 |  | User has no permission. | Configure the permission and try again. |
| KMS.0331 |  | The symmetric key is not support this operation. | Enter valid key type and try again. |
| KMS.0332 |  | This key is not support the signing algorithm. | Enter valid signing algorithm or contact customer service. |
| KMS.0333 |  | The signing algorithm SM2DSA_SM3 not support RAW signing. | Enter valid signing algorithm or contact customer service. |
| KMS.0334 |  | The cmk is used to encrypt and decrypt. | The cmk is used to encrypt and decrypt. |
| KMS.0335 |  | The cmk is used to sign and verify. | The cmk is used to sign and verify. |
| KMS.0336 |  | The current region does not support SM4. | Replace the algorithm or contact customer service. |
| KMS.0337 |  | The current region does not support SM2. | Replace the algorithm or contact customer service. |
| KMS.0338 |  | The custom keystore do not support rotation. | Contact customer service. |
| KMS.0339 |  | The custom keystore do not support import key. | Contact customer service. |
| KMS.0340 |  | not support keystore. | Contact customer service. |
| KMS.3801 |  | KMS key sync enable and configuration failed. | Try again later or Contact customer service. |
| KMS.3802 |  | Failed to sync operation convert to born region. | Contact customer service. |
| KMS.3803 |  | The key of born region is turn off sync ,so no operating can be performed. | Contact customer service. |
| KMS.3804 |  | AttestationDocument parsing failed. | Try again later or Contact customer service. |
| KMS.3805 |  | Failed to build digital envelope. | Try again later or Contact customer service. |
| KMS.3806 |  | Unable to obtain enclave root certificate, please contact technical support. | Contact technical support. |
| KMS.0401 |  | Tag list cannot be empty. | Enter valid parameters. |
| KMS.0402 |  | Invalid match value. | Enter valid parameters. |
| KMS.0403 |  | Invalid match key. | Enter valid parameters. |
| KMS.0404 |  | Invalid action. | Enter valid parameters. |
| KMS.0405 |  | Invalid tag value. | Enter valid parameters. |
| KMS.0406 |  | Invalid tag key. | Enter valid parameters. |
| KMS.0407 |  | Invalid tag list size. | Enter valid parameters. |
| KMS.0408 |  | Invalid resourceType. | Enter valid parameters. |
| KMS.0409 |  | Too many tags. | Delete unnecessary tags and try again. |
| KMS.0410 |  | Invalid tag value length. | Enter valid parameters. |
| KMS.0411 |  | Invalid tag key length. | Enter valid parameters. |
| KMS.0412 |  | Invalid tag list. | Enter valid parameters. |
| KMS.0413 |  | Too many tag values. | Enter valid parameters. |
| KMS.0414 |  | Invalid tags. | Enter valid parameters. |
| KMS.0415 |  | Invalid matches. | Enter valid parameters. |
| KMS.0416 |  | Invalid tag ID. | Enter a valid key tag. |
| KMS.0417 |  | Invalid offset. | Enter valid parameters. |
| KMS.0418 |  | Offset is not required. | Enter valid parameters. |
| KMS.1101 |  | Invalid key_alias. | Enter valid parameters. |
| KMS.1102 |  | Invalid realm. | Enter valid parameters. |
| KMS.1103 |  | Invalid key_description. | Enter valid parameters. |
| KMS.1104 |  | Duplicate key aliases. | Use another alias. |
| KMS.1105 |  | Too many keys. | Increase key quota or delete unnecessary keys. |
| KMS.1108 |  | Failed to create the default partition for the key. | Try again later or contact customer service. |
| KMS.1109 |  | Failed to create the route for the key. | Try again later or contact customer service. |
| KMS.1110 |  | Invalid alg_type. | Enter valid alg_type. |
| KMS.1114 |  | EC keys do not support to encrypt/decrypt. | Enter valid key to encrypt/decrypt. |
| KMS.1115 |  | Symmetric keys do not support to sign/verify. | Try again with asymmetric key. |
| KMS.1201 |  | The key is not disabled. | Disable the key. |
| KMS.1301 |  | The key is not enabled. | Enable the key. |
| KMS.1401 |  | Set the pending deletion period between 7 to 1096 days. | Enter valid parameters. |
| KMS.1402 |  | The key is already in Pending deletion state. | No further operation required. |
| KMS.1501 |  | The key is not in Pending deletion state. | Schedule deletion the key. |
| KMS.1601 |  | Invalid limit. | Enter valid parameters. |
| KMS.1602 |  | marker must be greater than or equals 0. | Enter valid parameters. |
| KMS.1603 |  | Invalid offset. | Enter valid parameters. |
| KMS.1801 |  | random_data_length must be 512 bits. | Enter valid parameters. |
| KMS.1802 |  | random_data_length must be a multiple of 8. | Enter valid parameters. |
| KMS.1901 |  | datakey_length must be in the range 8 bits to 8,192 bits. | Enter valid parameters. |
| KMS.1902 |  | key_spec can only be AES_128 or AES_256. | Enter valid parameters. |
| KMS.1903 |  | datakey_length must be a multiple of 8. | Enter valid parameters. |
| KMS.1904 |  | The rsa wrapping data key is over length 1520 bits. | Enter valid parameters. |
| KMS.2001 |  | datakey_length must be 512 bits. | Enter valid parameters. |
| KMS.2101 |  | Invalid plain_text. | Enter valid parameters. |
| KMS.2102 |  | datakey_plain_length must be 64 bytes. | Enter valid parameters. |
| KMS.2103 |  | Failed to verify the DEK hash. | Ensure the DEK is valid and try again, or contact customer service. |
| KMS.2104 |  | The length of plain_text does not match datakey_plain_length. | Enter valid parameters. |
| KMS.2105 |  | The symmetric key not support this encryption algorithm. | Enter valid parameters. |
| KMS.2106 |  | The rsa key not support this encryption algorithm. | Enter valid parameters. |
| KMS.2107 |  | The sm2 key not support this encryption algorithm. | Enter valid parameters. |
| KMS.2108 |  | The rsa encryption plain_text is over length. | Enter valid parameters. |
| KMS.2201 |  | Invalid cipher_text. | Enter valid parameters. |
| KMS.2202 |  | datakey_cipher_length must be 64 bytes. | Enter valid parameters. |
| KMS.2203 |  | Failed to verify the DEK hash. | Ensure the DEK is valid and try again, or contact customer service. |
| KMS.2204 |  | The length of cipher_text does not match datakey_cipher_length. | Enter valid parameters. |
| KMS.2301 |  | The quota value is beyond the maximum configurable limit. | Enter valid parameters. |
| KMS.2302 |  | New quota value must not less than old. | Enter valid parameters. |
| KMS.2303 |  | The quota type is not supported. | Enter valid parameters. |
| KMS.2304 |  | Can not update grant quota when no grant has created. | Create a grant and try again. |
| KMS.2305 |  | Can not update cmk quota when no cmk has created. | Create a cmk and try again. |
| KMS.2401 |  | Specify an operation in addition to create-grant. | Enter valid parameters. |
| KMS.2402 |  | Invalid user ID. | Enter valid parameters. |
| KMS.2403 |  | Failed to create the grant. | Try again later or contact customer service. |
| KMS.2404 |  | Too many CMK grants. | Increase grant quota or delete unnecessary grants. |
| KMS.2405 |  | Too many grants. | Increase grant quota or delete unnecessary grants. |
| KMS.2406 |  | The basic partition has no right to create grant. | Contact technical support. |
| KMS.2501 |  | Invalid grant ID. | Enter a valid grant ID. |
| KMS.2502 |  | grant_id and key_id do not match. | Ensure input grant_id matches key_id. |
| KMS.2601 |  | Token expired. | Obtain a new token. |
| KMS.2602 |  | Key expiration time must be later than the current time. | Set a valid key expiration time. |
| KMS.2603 |  | Key IDs in the imported key and token do not match. | Ensure the key ID in the imported key matches that in the token. |
| KMS.2604 |  | The external key plaintext length must be 32 bits. | Enter valid parameters. |
| KMS.2605 |  | Token verification failed. | Obtain a new token. |
| KMS.2606 |  | You are importing a deleted key again. The imported plaintext must be the same as the deleted key plaintext. | Ensure the plaintext of the imported key is the same as that of the deleted key. |
| KMS.2607 |  | The import sm4 plain key length must 16. | Enter valid parameters. |
| KMS.2608 |  | The imported asymmetric private key can not be null. | Enter valid parameters. |
| KMS.2609 |  | The imported asymmetric private is invalid. | Enter valid parameters. |
| KMS.2610 |  | The temporary key length must be 16 or 32. | Enter valid parameters. |
| KMS.2701 |  | Key material is not in Enabled or Disabled state and cannot be deleted. | Ensure that the key is in Enabled or Disabled state. |
| KMS.2702 |  | The imported private key material can not be deleted. | The imported private key material can not be deleted. |
| KMS.2801 |  | End_time must bigger than start_time. | Enter valid parameters. |
| KMS.2901 |  | Key rotation is not disabled. | Disable key rotation. |
| KMS.3001 |  | Invalid rotation_interval. | Enter valid parameters. |
| KMS.3103 |  | Invalid id of tenant. | Enter valid tenant id. |
| KMS.3201 |  | Generate order id failed. | Try again later or contact technical support. |
| KMS.3202 |  | Order resource failed. | Try again later or contact technical support. |
| KMS.3702 |  | Invalid kms status parameter. | Enter valid parameters. |
| KMS.3901 |  | The requested jobId cannot be found. | Contact technical support. |
| KMS.3902 |  | Invalid Service-Transaction-Id in request header. | Contact technical support. |
| KMS.3903 |  | Service-Transaction-Id is missing in request header. | Contact technical support. |
| KMS.4001 |  | Service name to notify is illegal. | Contact technical support. |
| KMS.4002 |  | Service url to notify is illegal. | Contact technical support. |
| KMS.5012 |  | Request PDP service failed. | Try again later or contact technical support. |
| KMS.5021 |  | Check pdp5 auth failed. | Try again later or contact technical support. |
| KMS.5022 |  | Tags are not compliant. | Try again later or contact technical support. |
| KMS.5023 |  | Pdp5 Header is invalid. | Try again later or contact technical support. |
| KMS.0341 |  | The hmac key do not support this operation. | Please input the correct parameter. |

