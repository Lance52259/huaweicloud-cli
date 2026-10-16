# IdentityCenterStore (IdentityCenterStore) Error Codes

This file is the model error code table for all operations of the service IdentityCenterStore. The "Common Error Codes" section of each operation document references this file.

| Error Code | HTTP Status | Description | Solution |
| --- | --- | --- | --- |
| IIC.1300 |  | Internal service error. | Contact technical support. |
| IIC.1301 |  | The instance already has an identity source connected. | Check whether the instance has an identity source connected. |
| IIC.1302 |  | No Organizations information found for the account. | Check whether the request parameter is correct. |
| IIC.1303 |  | Organizations not enabled. | Enable Organizations first. |
| IIC.1304 |  | Organizations operation error. | Contact technical support. |
| IIC.1305 |  | Only the Organizations administrator has permission to perform this operation. | Log in as the Organizations administrator and try again. |
| IIC.1306 |  | The principal is associated with an account. Disassociate the account and try again. | Disassociate the principal from the account and try again. |
| IIC.1307 |  | Principal not found or principal type not correct. | Check whether the principal exists and whether the principal type is correct. |
| IIC.1308 |  | Identity store not found. | Check whether the identity source exists. |
| IIC.1309 |  | Failed to obtain the PKI token. | Contact technical support. |
| IIC.1310 |  | Duplicate username or email address. | Try another username or email address. |
| IIC.1311 |  | The maximum number of users allowed in the identity source has been reached. | Check the user quota. If the quota does not meet your requirements, apply for a higher quota. |
| IIC.1312 |  | User not found. | Check whether the user exists. |
| IIC.1313 |  | User extended attributes not found. | Check whether the user attributes are complete. |
| IIC.1314 |  | The password complexity does not meet requirements. | Use a more complex password. |
| IIC.1315 |  | The new password must be different from the old password and one-time password. | Enter another password. |
| IIC.1316 |  | Unique user ID not found. | Check whether the request parameter is correct. |
| IIC.1317 |  | Repeat disablement. | Check whether the object has already been disabled. |
| IIC.1318 |  | Repeat enablement. | Check whether the object has already been enabled. |
| IIC.1319 |  | Username or password not found. | Check whether the username or password exists. |
| IIC.1320 |  | User disabled. | Check whether the user is enabled. |
| IIC.1321 |  | Duplicate email address. | Try another email address. |
| IIC.1322 |  | Algorithm not found. | Contact technical support. |
| IIC.1324 |  | The new password must be different from the username. | Enter another password. |
| IIC.1325 |  | Invalid one-time password. | Check whether the one-time password is correct. |
| IIC.1326 |  | Internal server error | Contact technical support. |
| IIC.1327 |  | Invalid SAML metadata. | Check whether the request parameter is correct. |
| IIC.1328 |  | IdP configuration already exists and cannot be created again. | Check whether the IdP configuration already exists. |
| IIC.1329 |  | The IdP configuration status is incorrect. | Check whether the IdP configuration status is correct. |
| IIC.1330 |  | IdP configuration not found. | Check whether the IdP configuration exists. |
| IIC.1331 |  | IdP tenant already exists. | Check whether the IdP tenant already exists. |
| IIC.1332 |  | IdP tenant not found. | Check whether the IdP tenant exists. |
| IIC.1333 |  | Failed to delete the provisioning tenant because it is associated with a token. | Delete the token first. |
| IIC.1334 |  | Token not found. | Check whether the token exists. |
| IIC.1335 |  | The maximum number of tokens has been reached. | Check the token quota. |
| IIC.1336 |  | Incorrect username. | Check whether the request parameter is correct. |
| IIC.1337 |  | No sufficient permissions. | Check whether you have permission to perform this operation. |
| IIC.1338 |  | The parameter value cannot be empty. | Check whether the parameter is correct. |
| IIC.1339 |  | Parameter error. Service instance not found. | Check whether the parameter is correct. |
| IIC.1341 |  | The display name of the group already exists. | Try another display name. |
| IIC.1342 |  | Failed to insert data into the database. | Check whether the data already exists. |
| IIC.1343 |  | Group not found. | Check whether the group exists. |
| IIC.1344 |  | Invalid alternative identifier. | Set the alternative identifier to external_id or unique_attribute. |
| IIC.1348 |  | Either external_id or unique_attribute is required. | Check whether the alternative identifier uses only one condition. |
| IIC.1349 |  | The path attribute must be unique. | Ensure that the path attribute is unique. |
| IIC.1351 |  | The maximum number of groups allowed in the identity source has been reached. | Check the group quota. If the quota does not meet your requirements, apply for a higher quota. |
| IIC.1352 |  | The identity source does not belong to the account. | Check whether the identity source belongs to the corresponding management account. |
| IIC.1353 |  | The display name of the user group cannot be empty. | Check whether the display name of the user group is valid. |
| IIC.1370 |  | The group membership already exists. | Check whether the user has been added to the group. |
| IIC.1371 |  | The path attribute must be unique. | Ensure that the path attribute is unique. |
| IIC.1372 |  | Group not found. | Check whether the group exists. |
| IIC.1373 |  | User not found. | Check whether the user exists. |
| IIC.1374 |  | Group membership not found. | Check whether the user is added to the group. |
| IIC.1375 |  | Member not found. | Check whether all requested members exist. |
| IIC.1380 |  | The start time must be earlier than the end time. | Ensure that the start time is earlier than the end time. |
| IIC.1381 |  | Request processing failed due to an unknown error, exception, or fault on the internal server. | Contact technical support. |
| IIC.1382 |  | Failed to permanently delete database data fields. | Check whether the data already exists. |
| IIC.1383 |  | Beta account ID required. | Use a beta account. |
| IIC.1384 |  | An error occurred in account tag query. | Check whether the request parameter is correct. |
| IIC.1385 |  | HTTP request header not found. | Check whether the required HTTP request header is contained. |
| IIC.1386 |  | Invalid HTTP request header. | Check whether the HTTP request header is valid. |
| IIC.1387 |  | MFA device not found. | Check whether the parameter is correct. |
| IIC.1388 |  | Check the MFA quota. | Failed to add MFA devices because the maximum number of MFA devices allowed for a user has been reached. |
| IIC.1389 |  | Incorrect authentication header pattern. | Check whether the authentication header pattern is correct. |
| IIC.1390 |  | HTTP request header not found. | Check whether the HTTP request header exists. |
| IIC.1391 |  | Incorrect request proof. | Check whether the request header parameter is correct. |
| IIC.1392 |  | Failed to obtain the STS credential. | Check whether the request parameter is correct. |
| IIC.1393 |  | Account frozen. Operation not allowed. | Check whether the account is frozen. |
| IIC.1394 |  | Account restricted. Operation not allowed. | Check whether the account is restricted. |
| IIC.1398 |  | Tenant not found. | Check whether the tenant exists. |
| IIC.1399 |  | Failed to obtain the bearer token. | Check whether the parameter is correct. |

