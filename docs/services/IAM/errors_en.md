# IAM (IAM) Error Codes

This file is the model error code table for all operations of the service IAM. The "Common Error Codes" section of each operation document references this file.

| Error Code | HTTP Status | Description | Solution |
| --- | --- | --- | --- |
| 1100 |  | Mandatory parameters are not specified. | Check the request parameters. |
| 1101 |  | Invalid username. | Check the username. |
| 1102 |  | Invalid email address. | Check the email address. |
| 1103 |  | Incorrect password. | Check the password. |
| 1104 |  | Invalid mobile number. | Check the mobile number. |
| 1105 |  | The value of xuser_type must be the same as that of xdomain_type. | Check whether the value of xuser_type is the same as that of xdomain_type. |
| 1106 |  | The country code and mobile number must be set at the same time. | Check whether the country code and mobile number have been both specified. |
| 1107 |  | The account administrator cannot be deleted. | This operation is not allowed. |
| 1108 |  | The new password must be different from the old password. | Enter another password. |
| 1109 |  | The username already exists. | The username already exists. |
| 1110 |  | The email address has already been used. | Enter another email address. |
| 1111 |  | The mobile number has already been used. | The mobile number has already been used. |
| 1113 |  | The values of xuser_id and xuser_type already exist. | Modify the values of xuser_id and xuser_type. |
| 1115 |  | The number of IAM users has reached the maximum allowed limit. | The number of IAM users has reached the maximum allowed limit. |
| 1117 |  | Invalid user description. | Modify the user description. |
| 1118 |  | The password is weak. | Enter another password. |
| 1120 |  | The access_mode parameter is invalid. | Check the access_mode parameter. |
| IAM.0007 |  | Request parameter %(key)s is invalid. | Check the request parameter. |
| IAM.0008 |  | Please scan the QR code first. | Scan the QR code first. |
| IAM.0009 |  | X-Subject-Token is invalid in the request. | Check the request parameter. |
| IAM.0010 |  | The QR code has already been scanned by another user. | No action is required. |
| IAM.0011 |  | Request body is invalid. | Check the request body. |
| IAM.0072 |  | '%(key)s' is a required property. | Contact technical support. |
| IAM.0073 |  | Invalid input for field '%(key)s'. The value is '%(value)s'. | Contact technical support. |
| IAM.0077 |  | Invalid policy type. | Contact technical support. |
| IAM.1000 |  | The role must be a JSONObject. | Check whether the request body contains the role object. |
| IAM.1001 |  | The display_name must be a string and cannot be left blank or contain spaces. | Check whether the value of display_name is correct. |
| IAM.1002 |  | The length [input length] of the display name exceeds 64 characters. | Check the length of the display_name field. |
| IAM.1003 |  | The display_name contains invalid characters. | Check whether the value of display_name is correct. |
| IAM.1004 |  | The type must be a string and cannot be left blank or contain spaces. | Check whether the value of type is correct. |
| IAM.1005 |  | Invalid type [input type]. | Check whether the value of type is correct. |
| IAM.1006 |  | The custom policy does not need a catalog. | Delete the catalog field. |
| IAM.1007 |  | The custom policy does not need a flag. | The custom policy does not need a flag. |
| IAM.1008 |  | The custom policy does not need a name. | Delete the name field. |
| IAM.1009 |  | The type of a custom policy must be 'AX' or 'XA'. | Change the value of the type field to AX or XA. |
| IAM.1010 |  | The catalog must be a string. | Check whether the value of catalog is correct. |
| IAM.1011 |  | The length [input length] of the catalog exceeds 64 characters. | Check the length of the catalog field. |
| IAM.1012 |  | Invalid catalog. | Check whether the value of catalog is correct. |
| IAM.1013 |  | The flag must be a string. | Check whether the value of flag is correct. |
| IAM.1014 |  | The value of the flag must be 'fine_grained'. | The value of the flag must be 'fine_grained'. |
| IAM.1015 |  | The name must be a string and cannot be left blank or contain spaces. | Specify the name field for system-defined roles. |
| IAM.1016 |  | The length of the name [input name] cannot exceed 64 characters. | Check whether the value of name is correct. |
| IAM.1017 |  | Invalid name. | Check whether the value of name is correct. |
| IAM.1018 |  | Invalid description. | Check whether the value of description is correct. |
| IAM.1019 |  | Invalid description_cn. | Check whether the value of description_cn is correct. |
| IAM.1020 |  | The policy must be a JSONObject. | Check whether the request body contains the policy object. |
| IAM.1021 |  | The size [input policySize] of the policy exceeds 6,144 characters. | The size [input policySize] of the policy exceeds 6,144 characters. |
| IAM.1022 |  | The length [input id length] of the ID exceeds 128 characters. | Check the length of the id field. |
| IAM.1023 |  | Invalid ID '[input id]'. | Check whether the value of id is correct. |
| IAM.1024 |  | The version of a fine-grained policy must be '1.1'. | Change the value of version to 1.1. |
| IAM.1025 |  | Fine-grained policies do not need depends. | Delete the depends field. |
| IAM.1026 |  | The version of an RBAC policy must be '1.0' or '1.1'. | Change the value of version to 1.0 or 1.1. |
| IAM.1027 |  | The Statement/Rules must be a JSONArray. | The version of an RBAC policy must be '1.0' or '1.1'. |
| IAM.1028 |  | The number of statements [input statement size] must be greater than 0 and less than or equal to 8. | Ensure that the policy contains 1 to 8 statements. |
| IAM.1029 |  | The value of Effect must be 'allow' or 'deny'. | Set the effect field to allow or deny. |
| IAM.1030 |  | The Action or NotAction must be a  JSONArray. | Check whether the value of action is correct. |
| IAM.1031 |  | The Action and NotAction cannot be set at the same time in a statement. | Delete the action or notAction field. |
| IAM.1032 |  | The OCP NotAction cannot be 'allow'. | Specify the notAction field as deny for OCP policies. |
| IAM.1033 |  | The number of actions [input action size] exceeds 100. | Ensure that the number of actions does not exceed 100. |
| IAM.1034 |  | The length [input urn length] of an action URN exceeds 128 characters. | Ensure that each action does not exceed 128 characters. |
| IAM.1035 |  | Action URN '[input urn]' contains invalid characters. | Check whether the value of action is correct. |
| IAM.1036 |  | Action '[input action]' has not been registered. | Register the action using APIs of the registration center. |
| IAM.1037 |  | The number of resource URIs [input Resource uri size ] must be greater than 0 and less than or equal to 20. | Check the number of resources. |
| IAM.1038 |  | Resource URI '[input resource uri]' is invalid. Old resources only support agencies. | Check whether each resource URI is correct. |
| IAM.1039 |  | Old policies do not support conditions. | Delete the condition field or use the new policy format. |
| IAM.1040 |  | The number of resources [input Resource size] must be greater than 0 and less than or equal to 10. | Check the number of URIs of each resource object. |
| IAM.1041 |  | The resource URI cannot be left blank or contain spaces. | Check whether each resource URI is correct. |
| IAM.1042 |  | The length [input   uri length] of a resource URI exceeds 1,500 characters. | Check the length of each resource URI. |
| IAM.1043 |  | A region must be specified. | A region must be specified. |
| IAM.1044 |  | Region '[input resource region  ]' of resource '[input resource]' is invalid. | Check whether the value of region is correct. |
| IAM.1045 |  | Resource URI '[input resource uri]' or service '[input resource split]' is invalid. | Check whether the service name is correct or register the service first. |
| IAM.1046 |  | Resource URI '[input resource]' or resource type '[input resource split]' is invalid. | Check whether the resource type is correct or register the resource type first. |
| IAM.1047 |  | Resource URI '[input resource uri]' contains invalid characters. | Check whether the resource URI is correct. |
| IAM.1048 |  | Resource URI '[input resource uri]' is too long or contains invalid characters. | Check whether the id field contains invalid characters. |
| IAM.1049 |  | The Resource must be a JSONObject or JSONArray. | Check whether the resource object is a JSON array. |
| IAM.1050 |  | The number of conditions [input condition size] must be greater than 0 and less than or equal to 10. | Specify at least one condition or delete unused conditions. |
| IAM.1051 |  | The values of Operator '[input operator]' cannot be null. | Enter a correct operator. |
| IAM.1052 |  | Invalid Attribute '[input attribute ]'. | Check the attribute value. |
| IAM.1053 |  | Attribute '[input attribute]' must be a JSONArray. | Check whether the attribute object is a JSON array. |
| IAM.1054 |  | The number [input attribute size ] of attributes '[input attribute]' for operator '[input operator]' must be greater than 0 and less than or equal to 10. | Check whether the number of attributes for each operator is correct. |
| IAM.1055 |  | Attribute '[input attribute ]' does not match operator '[input operator]'. | Check whether the attribute and operator match. |
| IAM.1056 |  | The length [condition length] of attribute '[input attribute]' for operator '[input operator]' must be greater than 0 and less than or equal to 1024 characters. | Check the total length of the condition object. |
| IAM.1057 |  | Value [input condition] of attribute [input attributes] for operator [input operator] contains invalid characters. | Check whether the condition field contains invalid characters. |
| IAM.1058 |  | The number of depends [input policyDepends size] exceeds 20. | Delete excessive dependent permissions. |
| IAM.1059 |  | Invalid key '{}'. | Modify or delete the invalid key in the policy request body. |
| IAM.1060 |  | The value of key '{}' must be a string. | Change the values of display_name and name to character strings. |
| IAM.1061 |  | Invalid TOTP passcode. | Check the request or contact technical support. |
| IAM.1062 |  | Login protection has been bound to mfa, the unbinding operation cannot be performed. | Check the request or contact technical support. |
| IAM.1101 |  | The request body size %s is invalid. | Check whether the request body is empty or larger than 32 KB. |
| IAM.1102 |  | The %s in the request body is invalid. | Check the attribute value in the request body by referring to the API Reference. |
| IAM.1103 |  | The %s is required in the request body. | Check the request body by referring to the API Reference. |
| IAM.1104 |  | The access key %s is in the blacklist. | Check whether the AK exists. |
| IAM.1105 |  | The access key %s has expired. | Create a new access key. |
| IAM.1106 |  | The user %s with access key %s cannot be found. | Check whether the user or agency corresponding to the AK exists. |
| IAM.1107 |  | The access key %s is inactive. | Enable the AK. |
| IAM.1108 |  | The securitytoken has expired. | Obtain a new temporary access key. |
| IAM.1109 |  | The project information cannot be found. | Check whether the project specified in the request body or token exists. If the fault persists, contact technical support. |
| IAM.0001 |  | The request you have made requires authentication. | Complete or check the authentication information. |
| IAM.0061 |  | Account locked. | Wait until the user is unlocked. |
| IAM.0062 |  | Incorrect password. | Enter the correct password. |
| IAM.0063 |  | Access token authentication failed. | Contact technical support. |
| IAM.0064 |  | The access token does not have permissions for the request. | Check the permissions of the IAM user. |
| IAM.0065 |  | HUAWEI IDs registered in European countries or regions (including Russia) cannot log in to HUAWEI CLOUD. | Log in using a supported account. |
| IAM.0066 |  | The token has expired. | Use a valid token. |
| IAM.0067 |  | Invalid token. | Enter a valid token. |
| IAM.0002 |  | You are not authorized to perform the requested action. | Check whether you have been granted the permissions required to perform this action. |
| IAM.0003 |  | Policy doesn't allow %(actions)s to be performed. | Check whether the action is allowed in the policy. |
| IAM.0080 |  | The user %s with access key %s is disabled. | Contact the security administrator of the user. |
| IAM.0081 |  | This user only supports console access, not programmatic access. | Contact the security administrator of the user to change the user's access type. |
| IAM.0082 |  | The user %s is disabled. | Contact the security administrator of the user. |
| IAM.0083 |  | You do not have permission to access the private region %s. | Select another region or contact the private region administrator. |
| IAM.0004 |  | Could not find %(target)s: %(target_id)s. | Check the request or contact technical support. |
| IAM.0005 |  | Conflict occurred when attempting to store %(type)s - %(details)s. | Check the request or contact technical support. |
| IAM.0020 |  | Original auth failover to other regions, please auth downgrade | The system will automatically downgrade the authentication. No action is required. |
| IAM.0012 |  | The throttling threshold has been reached. Threshold: %d times per %d seconds | Check the request or contact technical support. |
| IAM.0006 |  | An unexpected error prevented the server from fulfilling your request. | Contact technical support. |
| PAP5.0001 |  | Access denied. | Please check whether the action is allowed. |
| PAP5.0003 |  | Maximum identity policy attachments reached for the agency or trust agency. | Please detach excessive policies. |
| PAP5.0004 |  | Maximum identity policy attachments reached for the user group. | Please detach excessive policies. |
| PAP5.0005 |  | Maximum identity policy attachments reached for the IAM user. | Please detach excessive policies. |
| PAP5.0006 |  | A conflict occurred during concurrent modification. | Please retry in a while. |
| PAP5.0007 |  | A conflict occurred and cannot be deleted. | Please resolve the conflict. |
| PAP5.0010 |  | Invalid marker. | Please check whether the value of marker is correct. |
| PAP5.0011 |  | Invalid policy content. | Please check whether the value of policy document is correct. |
| PAP5.0012 |  | Agency or trust agency not found. | Please check the request or contact technical support. |
| PAP5.0014 |  | Authorized schema not found. | Please check the request or contact technical support. |
| PAP5.0015 |  | Deletion task not found. | Please check the request or contact technical support. |
| PAP5.0016 |  | User group not found. | Please check the request or contact technical support. |
| PAP5.0018 |  | Identity policy not found. | Please check the request or contact technical support. |
| PAP5.0019 |  | Identity policy attachment record not found. | Please check the request or contact technical support. |
| PAP5.0020 |  | Identity policy version not found. | Please check the request or contact technical support. |
| PAP5.0021 |  | IAM user not found. | Please check the request or contact technical support. |
| PAP5.0022 |  | Service-linked agency not found. | Please check the request or contact technical support. |
| PAP5.0023 |  | Service principal not found. | Please check the request or contact technical support. |
| PAP5.0024 |  | Maximum number of custom identity policies reached. | Please delete excessive custom identity policies. |
| PAP5.0025 |  | Identity policy already exists. | Please check the request or contact technical support. |
| PAP5.0026 |  | Identity policy already attached. | Please check the request or contact technical support. |
| PAP5.0027 |  | The size of the identity policy or the trust policy exceeds the non-whitespace character limit of %d. | Please shorten the document of the identity policy or the trust policy. |
| PAP5.0028 |  | Maximum number of versions for an identity policy reached. | Please delete excessive identity policy versions. |
| PAP5.0029 |  | Invalid trust agency name. | Please check whether the value of agency name is correct. |
| PAP5.0030 |  | Invalid path. | Please check whether the value of path is correct. |
| PAP5.0031 |  | The agency or the trust agency already exists. | Please check the request or contact technical support. |
| PAP5.0033 |  | Duplicate key. | Please check the request or contact technical support. |
| PAP5.0034 |  | Domain not found. | Please check the request or contact technical support. |
| PAP5.0035 |  | The maximum number of tags has been reached. | Please check the request or contact technical support. |
| PAP5.0036 |  | The tag value conflicts with preset tag policies. | Please check the request or contact technical support. |
| PAP5.0037 |  | Resource tag not found. | Please check the request or contact technical support. |
| PAP5.0038 |  | This operation is only supported by trust agencies. | Please check the request or contact technical support. |
| PAP5.0039 |  | The MFA device already exists. | Please check the request or contact technical support. |
| PAP5.0040 |  | Invalid caller. | Please check whether the caller is a user. |
| PAP5.0041 |  | Invalid serial number. | Please check whether the value of serial number is correct. |
| PAP5.0042 |  | The IAM user already exists. | Please check the request or contact technical support. |
| PAP5.0043 |  | The user group already exists. | Please check the request or contact technical support. |
| PAP5.0044 |  | The IAM user is in the group. | Please check the request. |
| PAP5.0045 |  | The login profile already exists. | Please check the request or contact technical support. |
| PAP5.0046 |  | missing header `x-user-profile` | Please check the request or contact technical support. |
| PAP5.0056 |  | Service-specific credential not found. | Please check the request or contact technical support. |
| PAP5.0057 |  | The service-specific credential already exists. | Please check the request or contact technical support. |
| PAP5.0058 |  | The number of service-specific credentials exceeds the quota. | Check the number of created service-specific credentials. |
| PAP5.0060 |  | ip address not in ip range | Please check whether the client IP address is within the IP range specified in the request body. |
| PAP5.0061 |  | Expired service-specific credentials cannot be updated. | Please check the request or contact technical support. |
| PAP5.0070 |  | invalid content type | Please check whether the value of the X-Content-Type request header is correct. |
| PAP5.0102 |  | OpenID Well-Known URL is empty | Provide a valid OpenID Well-Known URL |
| PAP5.0103 |  | Invalid URL and must end with '/.well-known/openid-configuration' | Ensure the URL ends with '/.well-known/openid-configuration' |
| PAP5.0104 |  | HTTPS protocol required | Use HTTPS protocol |
| PAP5.0105 |  | Invalid OIDC metadata | Provide valid OIDC metadata |
| PAP5.0106 |  | Issuer host does not match Well-Known URL host | Ensure the issuer host matches the Well-Known URL host |
| PAP5.0107 |  | Invalid issuer or Well-Known URL format | Provide valid issuer and Well-Known URL format |
| PAP5.0108 |  | JWKS URI must use HTTPS | Use HTTPS protocol for JWKS URI |
| PAP5.0109 |  | Well-Known endpoint unreachable | Ensure the Well-Known endpoint is accessible |
| PAP5.0110 |  | JWKS endpoint unreachable | Ensure the JWKS endpoint is accessible |
| PAP5.0111 |  | JWKS keys array is empty | Provide valid JWKS keys |
| PAP5.0112 |  | Invalid jwks format | Provide valid jwks format |
| PAP5.0115 |  | authorization_endpoint is required | Provide authorization_endpoint |
| PAP5.0116 |  | authorization_endpoint must use HTTPS | Use HTTPS protocol for authorization_endpoint |
| PAP5.0117 |  | id_token_signing_alg_values_supported is required | Provide id_token_signing_alg_values_supported |
| PAP5.0118 |  | id_token_signing_alg_values_supported must include RS256 | Include RS256 in id_token_signing_alg_values_supported |
| PAP5.0121 |  | OIDC provider already exists | Use a different name to create OIDC provider |
| PAP5.0122 |  | No such OIDC provider | Check if the OIDC provider name is correct |
| PAP5.0123 |  | OIDC providers limit exceeded | Delete unused OIDC providers and try again |
| PAP5.0124 |  | Thumbprints cannot be empty | Provide valid thumbprints |
| PAP5.0125 |  | Client id already exists | Use a different client id |
| PAP5.0126 |  | Client id not found | Check if the client id is correct |
| PAP5.0127 |  | Cannot remove the last client id | Keep at least one client id |
| PAP5.0128 |  | Invalid OIDC cert chain | Provide a valid OIDC cert chain |
| PAP5.0129 |  | Client ids cannot exceed 100 | Reduce the number of client ids |
| PAP5.0130 |  | Failed to retrieve or validate OIDC discovery document | Ensure the OIDC discovery document is accessible and valid |
| PAP5.0131 |  | Failed to retrieve or validate JWK set | Ensure the JWK set is accessible and valid |
| PAP5.0136 |  | Saml provider already exists | Use a different name to create SAML provider |
| PAP5.0137 |  | No such saml provider | Check if the SAML provider name is correct |
| PAP5.0138 |  | Saml providers limit exceeded | Delete unused SAML providers and try again |
| PAP5.0139 |  | Private key not found | Provide a valid private key |
| PAP5.0140 |  | Invalid saml metadata | Provide valid saml metadata |
| PAP5.0141 |  | Invalid saml private key | Provide a valid saml private key |
| PAP5.0142 |  | Private key limit exceeded | Delete unused private keys and try again |
| PAP5.0143 |  | Assertion encryption need private key | Provide a private key for assertion encryption |
| PAP5.0257 |  | the input is invalid | Please check the request or contact technical support. |

