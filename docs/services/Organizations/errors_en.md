# Organizations (Organizations) Error Codes

This file is the model error code table for all operations of the service Organizations. The "Common Error Codes" section of each operation document references this file.

| Error Code | HTTP Status | Description | Solution |
| --- | --- | --- | --- |
| Organizations.1001 |  | Failed to verify permissions. | Check whether the API is called by the management account. |
| Organizations.1002 |  | Failed to verify permissions. | Check whether the API is called by the management account or the account registered as a delegated administrator. |
| Organizations.1003 |  | Concurrent modification | Try again later. |
| Organizations.1004 |  | An error occurred when generating the administrator token. | Try again later. If the operation fails again, contact the administrator. |
| Organizations.1005 |  | Failed to query the enterprise accounts. | Check whether the account is the master account or a member account of the enterprise. |
| Organizations.1006 |  | Failed to upgrade the permission. | Try again later. If the operation fails again, contact the administrator. |
| Organizations.1007 |  | Fine-grained authentication failed. | Check whether the user has the access permission. |
| Organizations.1008 |  | Bad request for a fine-grained authentication. | Contact the administrator. |
| Organizations.1009 |  | Bad request for a role switching. | Contact the administrator. |
| Organizations.1010 |  | Request header not found. | Check whether all request headers required for calling the API are available. |
| Organizations.1011 |  | Bad request for invalid user profile. | Contact the administrator. |
| Organizations.1012 |  | Bad request for invalid context attributes. | Contact the administrator. |
| Organizations.1013 |  | Invalid marker. | Enter a valid marker value. |
| Organizations.1014 |  | Invalid proof request header. | Ensure that proof request header is valid. |
| Organizations.1015 |  | Failed to verify permissions. | Check whether the API is called by a member account. |
| Organizations.1016 |  | Failed to obtain tags. | Contact the administrator. |
| Organizations.1017 |  | Failed to obtain information about the project. | Contact the administrator. |
| Organizations.1018 |  | Failed to verify permissions. | Check whether the API is called by a member account. |
| Organizations.1019 |  | Failed to obtain the user information. | Contact the administrator. |
| Organizations.1020 |  | Failed to verify the certificate. | Contact the administrator. |
| Organizations.1021 |  | Invalid token request header. | Ensure that authorization request header is valid. |
| Organizations.1022 |  | Failed to query the restricted list. | Contact the administrator. |
| Organizations.1023 |  |  |  |
| Organizations.1100 |  | Organization not found. | Check whether the Organizations service is enabled for the current account. |
| Organizations.1101 |  | A conflict occurred when creating an organization. | Check whether the current account is already a member account of the organization. |
| Organizations.1102 |  | Failed to delete an organization. | Check whether all member accounts, OUs, and policies have been removed from the organization. |
| Organizations.1103 |  | Failed to create an organization (for the enterprise master account). | Check whether the current account is the master enterprise account. |
| Organizations.1104 |  | The operation is restricted and access is not allowed. | Check whether the account is restricted. |
| Organizations.1105 |  | The operation is frozen and access is not allowed. | Check whether the account is frozen. |
| Organizations.1200 |  | OU not found. | Check whether the OU is available. |
| Organizations.1201 |  | Root or OU not found based on a parent OU ID. | Check whether the parent OU ID is available. |
| Organizations.1202 |  | OU not empty | Check whether the OU is empty of accounts and child OUs. |
| Organizations.1203 |  | Maximum levels for an OU exceeded. | Check whether the levels for an OU exceed the maximum allowed. |
| Organizations.1204 |  | Maximum number of OUs exceeded. | Check whether the number of OUs exceeds the maximum allowed. |
| Organizations.1205 |  | Duplicate OU names. | Check whether each OU name is unique under its parent OU. |
| Organizations.1300 |  | Account not found. | Check whether the account is valid. |
| Organizations.1301 |  | Account creation status not found. | Check whether the input create_account_status_id is correct. |
| Organizations.1302 |  | Incorrect source_parent_id. | Check whether the input source_parent_id is correct. |
| Organizations.1303 |  | Incorrect destination_parent_id. | Check whether the input destination_parent_id is correct. |
| Organizations.1304 |  | Management account or administrator account not allowed to leave an organization. | Check whether the account that attempts to leave an organization is the management account or administrator account of the organization. |
| Organizations.1305 |  | Maximum number of accounts in an organization exceeded. | Check whether the number of accounts in the organization exceeds the maximum. |
| Organizations.1306 |  | Account already being a member of an organization. | Check whether the account is already a member of the organization. |
| Organizations.1307 |  | Account already invited. | Check whether the account has been invited. |
| Organizations.1308 |  | Accounts cannot be invited (only for enterprise member accounts). | Check whether the account is a member account of the master account used by the organization administrator. |
| Organizations.1309 |  | The account cannot be invited because it is at a site different from the current organization. | Ensure that the management account and the invited account are at the same site. |
| Organizations.1310 |  | The account cannot be invited because its type is currently not supported. | Ensure that the account is a member account. |
| Organizations.1400 |  | Handshake not found. | Check whether the handshake is correct. |
| Organizations.1401 |  | Incorrect handshake state (This operation should be performed only when the handshake is in the pending state). | Check whether the handshake state is the required one. |
| Organizations.1402 |  | Daily handshake cancellations exceeding the maximum. | Check whether the number of daily attempts to cancel handshakes exceeds the maximum. |
| Organizations.1500 |  | Delegated administrator not found. | Check whether the delegated administrator exists. |
| Organizations.1501 |  | Conflict for delegated administrator. | Check whether the delegated administrator exists. |
| Organizations.1600 |  | Policy not found. | Check whether the policy is available. |
| Organizations.1601 |  | Policy not attached. | Check whether the policy is attached to any entity. |
| Organizations.1602 |  | Entity not available for policy attachment. | Check whether the entity to which the policy will be attached is available. |
| Organizations.1603 |  | Conflict for policy attachment. | Check whether the policy has been attached to the entity. |
| Organizations.1604 |  | No entity attached to the policy. | Check whether the policy is attached to an entity. |
| Organizations.1605 |  | Modification not allowed for a built-in policy. | Check whether the policy you are modifying is a built-in policy. |
| Organizations.1606 |  | Maximum number of policies exceeded. | Check whether the number of attempts to create policies exceeds the maximum. |
| Organizations.1607 |  | Maximum number of policies attached to an entity exceeded. | Check whether the number of policies attached to the entity exceeds the maximum. |
| Organizations.1608 |  | Invalid policy format. | Check whether the format of the policy content is correct. |
| Organizations.1609 |  | Root OU not found. | Check whether the ID of the root OU is correct. |
| Organizations.1610 |  | Policy type of the root OU not found. | Check whether the input parameter is correct. |
| Organizations.1611 |  | Incorrect state of the policy type for the root OU. | Check whether the input parameter is correct. |
| Organizations.1612 |  | Duplicate policy names found in the same organization. | Check whether the policy name is unique in the organization. |
| Organizations.1613 |  | Service control policy disabled. | Check whether the service control policy is disabled. |
| Organizations.1614 |  | Detaching the last policy not allowed. | Check whether the policy to be detached is the last one for the entity. |
| Organizations.1615 |  | Policy name cannot contain only white spaces | Check whether the policy name is valid. |
| Organizations.1616 |  | Policy being modified. | Try again later. |
| Organizations.1617 |  | Failed to enable or disable the policy type. | Try again later. |
| Organizations.1618 |  | The policy type is not supported. | Check whether the policy type is correct. |
| Organizations.1619 |  | The parameter length exceeds the allowed limit. | Enter a maximum of 5120 characters. |
| Organizations.1700 |  | Tag not found. | Check whether the tag is available. |
| Organizations.1701 |  | Resource with the tag not found. | Check whether the resource which the tag is attached is available. |
| Organizations.1702 |  | Tag already exists. | Check whether the resource already has the tag. |
| Organizations.1703 |  | Tag quota exceeded. | Check whether the number of tags exceeds the maximum allowed on the resource. |
| Organizations.1800 |  | Invalid quota value. | Check whether the input quota value is correct. |
| Organizations.1900 |  | Trusted service not found. | Check whether the input parameter is correct. |
| Organizations.1901 |  | Conflict for trusted service. | Check whether the trusted service already exists. |
| Organizations.1902 |  | The delegated administrator is not specified. | Set a delegated administrator for the current service. |
| Organizations.2000 |  | Failed to create the service-linked agency. | Check whether the input parameter is correct. |
| Organizations.2001 |  | App name missing. | Check whether the app name is missing. |
| Organizations.2002 |  | Conflict for the service-linked agency. | Check whether the service-linked agency already exists. |
| Organizations.2003 |  | Failed to delete the service-linked delegated administrator. | Check whether the input parameter is correct. |
| Organizations.2004 |  | Service-linked agency not found. | Check whether the service-linked agency is available. |
| Organizations.2005 |  | App name not found. | Check whether the app name is correct. |
| Organizations.2006 |  | JWT token malformed. | Check whether the JSON Web Token (JWT) token is correct. |
| Organizations.2007 |  | Failed to create the service-linked agency. | Check whether the permission is authorized based on the error cause. |
| Organizations.2100 |  | Either parent OU ID or child OU ID required. | Verify that either parent OU ID or child OU ID is provided. |
| Organizations.2101 |  | Conflict for service_principal or app_name. | Check whether service_principal or app_name already exists. |
| Organizations.2102 |  | Service not found. | Check whether the input service_principal is correct. |
| Organizations.2103 |  | Failed to obtain the service_principal. | Check whether the input parameter is correct. |
| Organizations.2104 |  | Entity not found. | Check whether the entity ID is correct. If the entity is newly created, try again later. |
| Organizations.2105 |  | The policy type is invalid. | Check the policy type (tag_policy). |
| Organizations.2106 |  | service_principal not registered with IAM. | Check whether service_principal has been registered with IAM. |
| Organizations.2200 |  | Incorrect time format or range. | Check whether the input parameter is correct. |
| Organizations.2201 |  | Failed to change account association. | Contact the administrator. |
| Organizations.2202 |  | Master-member account associations have been changed too many times. | Do not frequently change the master-member account associations. (A member account is allowed to change its association with the master account for ten times or less per month.) |

