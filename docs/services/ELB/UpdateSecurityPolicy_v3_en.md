# UpdateSecurityPolicy

This API is used to update a custom security policy.
[This function is unsupported in the **eu-nl** region. Please do not use it.](tag:dt)

- Service: ELB (ELB)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/elb/security-policies/{{security_policy_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --security_policy_id
    required    string    path    **Definition**: Specifies the ID of the custom security policy.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --security_policy.ciphers.[N]
    optional    array<string>    body    **Definition**: Lists the cipher suites supported by the custom security policy.
    
    **Constraints**: The protocol and cipher suite must match. At least one cipher suite must match the protocol.
    
    **Range**:
    ECDHE-RSA-AES256-GCM-SHA384,ECDHE-RSA-AES128-GCM-SHA256,
    ECDHE-ECDSA-AES256-GCM-SHA384, ECDHE-ECDSA-AES128-GCM-SHA256,
    AES128-GCM-SHA256, AES256-GCM-SHA384, ECDHE-ECDSA-AES128-SHA256,
    ECDHE-RSA-AES128-SHA256, AES128-SHA256,AES256-SHA256,
    ECDHE-ECDSA-AES256-SHA384, ECDHE-RSA-AES256-SHA384,
    ECDHE-ECDSA-AES128-SHA, ECDHE-RSA-AES128-SHA, ECDHE-RSA-AES256-SHA,
    ECDHE-ECDSA-AES256-SHA, AES128-SHA, AES256-SHA, CAMELLIA128-SHA,
    DES-CBC3-SHA, CAMELLIA256-SHA, ECDHE-RSA-CHACHA20-POLY1305,
    ECDHE-ECDSA-CHACHA20-POLY1305, TLS_AES_128_GCM_SHA256,
    TLS_AES_256_GCM_SHA384, TLS_CHACHA20_POLY1305_SHA256,
    TLS_AES_128_CCM_SHA256, TLS_AES_128_CCM_8_SHA256
    
    **Default value**: N/A
    
    > You can match the protocol and cipher suite based on system security policy.
  --security_policy.description
    optional    string    body    **Definition**: Specifies the description of the custom security policy.
    
    **Constraints**: N/A
    
    **Range**: 0 to 255 characters.
    
    **Default value**: N/A
  --security_policy.name
    optional    string    body    **Definition**: Specifies the name of the custom security policy.
    
    **Constraints**: N/A
    
    **Range**: 0 to 255 characters.
    
    **Default value**: N/A
  --security_policy.protocols.[N]
    optional    array<string>    body    **Definition**: Lists the TLS protocols supported by the custom security policy.
    
    **Constraints**: N/A
    
    **Range**: **TLSv1**, **TLSv1.1**, **TLSv1.2**, and **TLSv1.3**.
    
    **Default value**: N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ELB UpdateSecurityPolicy/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ELB UpdateSecurityPolicy/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "security_policy": {
      "ciphers": [
        {}
      ],
      "description": "string",
      "name": "string",
      "protocols": [
        {}
      ]
    }
  },
  "path": {
    "project_id": "value",
    "security_policy_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ELB UpdateSecurityPolicy/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  security_policy.id
    string    **Definition**: Specifies the ID of the custom security policy.
    
    **Range**: N/A
  security_policy.project_id
    string    **Definition**: Specifies the project ID of the custom security policy.
    
    **Range**: N/A
  security_policy.name
    string    **Definition**: Specifies the name of the custom security policy.
    
    **Range**: N/A
  security_policy.description
    string    **Definition**: Provides supplementary information about the custom security policy.
    
    **Range**: N/A
  security_policy.listeners.[N].id
    string    **Definition**: Specifies the listener ID.
    
    **Range**: N/A
  security_policy.protocols.[N]
    array<string>    **Definition**: Lists the TLS protocols supported by the custom security policy.
    
    **Range**: N/A
  security_policy.ciphers.[N]
    array<string>    **Definition**: Lists the cipher suites supported by the custom security policy.
    
    **Range**: N/A
  security_policy.enterprise_project_id
    string    **Definition**: Specifies the ID of the enterprise project.
    
    **Range**:
    - **0**: The resource belongs to the default enterprise project.
    - A string in UUID format indicates a non-default enterprise project.
    
    [This parameter is unsupported. Please do not use it.](tag:dt,hcso_dt)
  security_policy.created_at
    string    **Definition**: Specifies the creation time.
    
    **Range**: The value must be a UTC time in the *yyyy-MM-dd'T'HH:mm:ss'Z'* format.
  security_policy.updated_at
    string    **Definition**: Specifies the update time.
    
    **Range**: The value must be a UTC time in the *yyyy-MM-dd'T'HH:mm:ss'Z'* format.
  request_id
    string    **Definition**: Specifies the request ID.
    
    **Range**: The value is automatically generated, and can contain characters including digits, lowercase letters, and hyphens (-).
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "request_id": "7fa73388-06b7-476d-9b0b-64f83de86ed4",
  "security_policy": {
    "ciphers": [
      "CAMELLIA128-SHA",
      "TLS_CHACHA20_POLY1305_SHA256",
      "TLS_AES_128_CCM_SHA256",
      "TLS_AES_128_CCM_8_SHA256"
    ],
    "created_at": "2021-03-20T09:48:14Z",
    "description": "",
    "enterprise_project_id": "0",
    "id": "c73e0138-9bdc-40fb-951e-6a1598266ccd",
    "listeners": [
      {
        "id": "8e92b7c3-cdae-4039-aa62-c76d09a5950a"
      }
    ],
    "name": "update_securitypolicy",
    "project_id": "7a9941d34fc1497d8d0797429ecfd354",
    "protocols": [
      "TLSv1.2",
      "TLSv1.1",
      "TLSv1.3"
    ],
    "updated_at": "2021-03-26T01:30:31Z"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
