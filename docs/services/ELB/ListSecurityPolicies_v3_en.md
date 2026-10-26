# ListSecurityPolicies

This API is used to query custom security policies.
[This function is unsupported in the **eu-nl** region. Please do not use it.](tag:dt)

- Service: ELB (ELB)
- API Version: v3
- Request: `GET /v3/{{project_id}}/elb/security-policies`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --ciphers
    optional    array<string>    query    Specifies the cipher suites supported by the custom security policy. Multiple cipher suites are separated using colons.
    
    Multiple cipher suites can be used for query in the format of *ciphers=xxx&ciphers=xxx*.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --description
    optional    array<string>    query    **Definition**: Specifies the description of the custom security policy.
    
    Multiple descriptions can be used for query in the format of *description=xxx&description=xxx*.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --id
    optional    array<string>    query    **Definition**: Specifies the ID of the custom security policy.
    
    Multiple IDs can be used for query in the format of *id=xxx&id=xxx*.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --limit
    optional    integer    query    **Definition**: Specifies the number of records returned on each page.
    
    **Constraints**: N/A
    
    **Range**: 0 to 2000
    
    **Default value**: 2000
  --marker
    optional    string    query    **Definition**: Specifies the ID of the last record on the previous page.
    
    **Constraints**:
    + This parameter must be used together with **limit**.
    + If the parameter is not specified, only resources on the first page are queried.
    + This parameter cannot be left blank or set to an invalid ID.
    
    **Range**: N/A
    
    **Default value**: N/A
  --name
    optional    array<string>    query    **Definition**: Specifies the name of the custom security policy.
    
    Multiple names can be used for query in the format of *name=xxx&name=xxx*.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --page_reverse
    optional    boolean    query    **Definition**: Specifies whether to use reverse query.
    
    **Constraints**:
    + This parameter must be used together with **limit**.
    + If **page_reverse** is set to **true** and you want to query the resources on the previous page, set the value of **marker** to the value of **previous_marker**.
    
    **Range**:
    + **true**: Query resources on the previous page.
    + **false**: Query resources on the next page.
    
    **Default value**: **false**
  --protocols
    optional    array<string>    query    **Definition**: Specifies the TLS protocols of the custom security policy. Multiple protocols are separated by spaces.
    
    Multiple protocols can be used for query in the format of *protocols=xxx&protocols=xxx*.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ELB ListSecurityPolicies/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ELB ListSecurityPolicies/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "ciphers": [
      "value1"
    ],
    "description": [
      "value1"
    ],
    "id": [
      "value1"
    ],
    "limit": 1,
    "marker": "value",
    "name": [
      "value1"
    ],
    "page_reverse": true,
    "protocols": [
      "value1"
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ELB ListSecurityPolicies/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  security_policies.[N].id
    string    **Definition**: Specifies the ID of the custom security policy.
    
    **Range**: N/A
  security_policies.[N].project_id
    string    **Definition**: Specifies the project ID of the custom security policy.
    
    **Range**: N/A
  security_policies.[N].name
    string    **Definition**: Specifies the name of the custom security policy.
    
    **Range**: N/A
  security_policies.[N].description
    string    **Definition**: Provides supplementary information about the custom security policy.
    
    **Range**: N/A
  security_policies.[N].listeners.[N].id
    string    **Definition**: Specifies the listener ID.
    
    **Range**: N/A
  security_policies.[N].protocols.[N]
    array<string>    **Definition**: Lists the TLS protocols supported by the custom security policy.
    
    **Range**: N/A
  security_policies.[N].ciphers.[N]
    array<string>    **Definition**: Lists the cipher suites supported by the custom security policy.
    
    **Range**: N/A
  security_policies.[N].enterprise_project_id
    string    **Definition**: Specifies the ID of the enterprise project.
    
    **Range**:
    - **0**: The resource belongs to the default enterprise project.
    - A string in UUID format indicates a non-default enterprise project.
    
    [This parameter is unsupported. Please do not use it.](tag:dt,hcso_dt)
  security_policies.[N].created_at
    string    **Definition**: Specifies the creation time.
    
    **Range**: The value must be a UTC time in the *yyyy-MM-dd'T'HH:mm:ss'Z'* format.
  security_policies.[N].updated_at
    string    **Definition**: Specifies the update time.
    
    **Range**: The value must be a UTC time in the *yyyy-MM-dd'T'HH:mm:ss'Z'* format.
  request_id
    string    **Definition**: Specifies the request ID.
    
    **Range**: The value is automatically generated, and can contain characters including digits, lowercase letters, and hyphens (-).
  page_info.previous_marker
    string    **Definition**: Specifies the ID of the first record in the pagination query result. If **page_reverse** is set to **true**, this parameter is used together to query resources on the previous page.
    
    **Range**: N/A
  page_info.next_marker
    string    **Definition**: Specifies the ID of the last record in the pagination query result. It is usually used to query resources on the next page.
    
    **Range**: N/A
  page_info.current_count
    integer    **Definition**: Specifies the number of records returned on the current page.
    
    **Range**: N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "page_info": {
    "current_count": 2,
    "next_marker": "04e5d426-628c-42db-867c-fcaefbed2cab",
    "previous_marker": "03cf511a-d130-445e-9b02-12d7049ddabf"
  },
  "request_id": "88424a61-6fa1-4850-aa8b-ce31d78abcf2",
  "security_policies": [
    {
      "ciphers": [
        "AES128-SHA",
        "TLS_AES_128_GCM_SHA256",
        "TLS_AES_256_GCM_SHA384",
        "TLS_CHACHA20_POLY1305_SHA256",
        "TLS_AES_128_CCM_SHA256",
        "TLS_AES_128_CCM_8_SHA256"
      ],
      "created_at": "2021-02-06T10:07:10Z",
      "description": "",
      "enterprise_project_id": "0",
      "id": "03cf511a-d130-445e-9b02-12d7049ddabf",
      "listeners": [
        {
          "id": "6f7c0d75-81c4-4735-87a0-dc5df0f27f5a"
        }
      ],
      "name": "test_security_policy",
      "project_id": "7a9941d34fc1497d8d0797429ecfd354",
      "protocols": [
        "TLSv1",
        "TLSv1.3"
      ],
      "updated_at": "2021-02-06T10:07:10Z"
    },
    {
      "ciphers": [
        "CAMELLIA128-SHA",
        "TLS_AES_256_GCM_SHA384",
        "TLS_CHACHA20_POLY1305_SHA256",
        "TLS_AES_128_CCM_SHA256",
        "TLS_AES_128_CCM_8_SHA256"
      ],
      "created_at": "2021-02-06T10:01:58Z",
      "description": "",
      "enterprise_project_id": "0",
      "id": "04e5d426-628c-42db-867c-fcaefbed2cab",
      "listeners": [
        {
          "id": "e19b7379-807e-47fb-b53d-46aff540580c"
        }
      ],
      "name": "update_securitypolicy",
      "project_id": "7a9941d34fc1497d8d0797429ecfd354",
      "protocols": [
        "TLSv1.2",
        "TLSv1.1",
        "TLSv1.3"
      ],
      "updated_at": "2021-03-20T07:18:59Z"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
