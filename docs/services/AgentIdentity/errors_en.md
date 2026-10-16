# AgentIdentity (AgentIdentity) Error Codes

This file is the model error code table for all operations of the service AgentIdentity. The "Common Error Codes" section of each operation document references this file.

| Error Code | HTTP Status | Description | Solution |
| --- | --- | --- | --- |
| 1 |  | Access denied. | Please check your permissions. |
| 2 |  | Missing header `x-user-profile`. | Please check your header. |
| 3 |  | The credential provider vendor not supported. | Please check the credential provider vendor. |
| 4 |  | No such credential provider. | Please check your credential provider. |
| 5 |  | Credential provider already exists. | Please check your credential provider. |
| 6 |  | Invalid OIDC configuration. | Please check your OIDC configuration. |
| 7 |  | Invalid marker. | Please check your marker. |
| 8 |  | Invalid URL and must end with '/.well-known/openid-configuration'. | Please check your URL. |
| 9 |  | HTTPS protocol required for {0}. | Please check your HTTPS protocol. |
| 10 |  | Invalid OIDC metadata. | Please check your OIDC metadata. |
| 11 |  | Well-Known endpoint unreachable. | Please check your Well-Known endpoint. |
| 12 |  | JWKS endpoint unreachable. | Please check your JWTS endpoint. |
| 13 |  | JWKS keys array is empty. | Please check your JWTS keys. |
| 14 |  | Invalid JWKS format. | Please check your JWTS format. |
| 15 |  | Authorization_endpoint is required. | Please check your authorization_endpoint. |
| 16 |  | Id_token_signing_alg_values_supported is required. | Please check your Id_token_signing_alg_values_supported. |
| 17 |  | Id_token_signing_alg_values_supported must include RS256. | Please check your Id_token_signing_alg_values_supported. |
| 18 |  | Issuer host does not match Well-Known URL host. | Please check your issuer host and Well-Known URL host. |
| 19 |  | Invalid issuer or Well-Known URL format. | Please check your issuer and Well-Known URL format. |
| 20 |  | Issuer is required. | Please check your issuer. |
| 21 |  | Token_endpoint is required. | Please check your token_endpoint. |
| 22 |  | No such token vault. | Please check your token vault. |
| 23 |  | No such workload identity. | Please check your workload identity. |
| 24 |  | WorkloadIdentity is linked to a service and cannot be deleted by the caller. | Please check your workload identity. |
| 25 |  | Authorizer type does not match authorizer configuration. | Please check your Authorizer type and authorizer configuration. |
| 26 |  | Invalid custom claims. | Please check your custom claims. |
| 27 |  | Workload identity already exists. | Please check your workload identity. |
| 28 |  | Authorizer configuration already exists. | Please check your authorizer configuration. |
| 29 |  | No such identity provider. | Please check your identity provider. |
| 30 |  | No such authorizer configuration. | Please check your authorizer configuration. |
| 31 |  | Invalid agency urn. | Please check your agency urn. |
| 32 |  | Duplicate key for: {0}. | Please check your key. |
| 1001 |  | Bad request. | Please try again. |
| 1002 |  | Concurrent modification. | Please try again. |
| 1003 |  | CSMS service rate limit exceeded. | Please try again later. |

