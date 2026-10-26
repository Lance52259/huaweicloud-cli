# CreateCloudWafPostPaidResource

This API is used to enable the pay-per-use feature billing.

- Service: WAF (WAF)
- API Version: v1
- Request: `POST /v1/{{project_id}}/waf/postpaid`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --region
    required    string    header    **Definition**
    Region ID.
    **Constraints**
    Region IDs supported by Huawei Cloud.
    **Range**
    N/A
    **Default Value**
    N/A
  --enterprise_project_id
    optional    string    query    **Definition**
    Obtain the enterprise project ID by calling the **ListEnterpriseProject** API of Enterprise Project Management Service (EPS). To obtain the resource details in all enterprise projects of a user, set this parameter to **all_granted_eps**.
    **Constraints**
    N/A
    **Range**
     - **0**: the default enterprise project.
     - **all_granted_eps**: all enterprise projects.
     - *A specific enterprise project ID*: Enter a maximum of 36 characters.
    **Default Value**
    0
  --console_area
    required    string    body    Website the account belongs to. The value is hec-hk for Huawei Cloud International website.
  --extend_params
    optional    object    body    **Definition**
    Extended parameters
    **Range**
    N/A
  --postpaid_name
    optional    string    body    **Definition**
    Name of the pay-per-use feature.
    **Constraints**
    N/A
    **Range**
     - CLOUD_WAF: Pay-per-use cloud WAF
     - LARGE_MODEL_FIREWALL_AI_GUARD_DETECT: AI security guardrail
    **Default Value**
    CLOUD_WAF
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WAF CreateCloudWafPostPaidResource --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WAF CreateCloudWafPostPaidResource --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "console_area": "value",
    "extend_params": "value",
    "postpaid_name": "value"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud WAF CreateCloudWafPostPaidResource --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  type
    integer    The edition for the cloud WAF instance.
    - -2: Frozen
    - 1: Not subscribed
    - 2: Standard edition
    - 3: Professional edition
    - 4: Platinum edition
    - 7: Starter edition
    - 22: Pay-per-use edition
  resources.[N].resourceId
    string    **Definition**
    Resource ID
    **Range**
    N/A
  resources.[N].cloudServiceType
    string    **Definition**
    Cloud service category
    **Range**
    N/A
  resources.[N].resourceType
    string    **Definition**
    Cloud service resource type
    **Range**
    - hws.resource.type.waf: yearly/monthly cloud-mode WAF
    - hws.resource.type.waf.domain: domain name expansion packages in yearly/monthly cloud-mode WAF
    - hws.resource.type.waf.bandwidth: yearly/monthly bandwidth expansion package for cloud WAF instances
    - hws.resource.type.waf.rule: cloud mode yearly/monthly WAF rule expansion package
    - hws.resource.type.waf.payperuserequest: requests to pay-per-use WAF instances
    - hws.resource.type.waf.payperusedomain: domain names protected with pay-per-use WAF instances
    - hws.resource.type.waf.payperuserule: rules created in pay-per-use WAF instances
  resources.[N].resourceSpecCode
    string    **Definition**
    Cloud service resource specifications
    **Range**
    N/A
  resources.[N].status
    integer    **Definition**
    Resource status
    **Range**
    - 0: unfrozen/normal
    - 1: frozen
    - 2: delete
  resources.[N].expireTime
    string    **Definition**
    Expires
    **Range**
    N/A
  resources.[N].resourceSize
    integer    **Definition**
    Quantity
    **Range**
    N/A
  resources.[N].timestamp
    integer    **Definition**
    Resource creation time.
    **Range**
    N/A
  resources.[N].relativeType
    integer    **Definition**
    When the resource is an auxiliary resource, such as domain name extension package, bandwidth extension package, rule extension package, or advanced function extension package, this parameter describes the relationship between the auxiliary resource and the primary resource.
    **Range**
     - **0**: The auxiliary resource is mounted to the primary resource.
     - **1**: The auxiliary resource is bound to the primary resource.
     - **2**: The auxiliary resource belongs to the primary resource.
  resources.[N].region
    string    **Definition**
    ID of the region where the resource belongs.
    **Range**
    N/A
  isNewUser
    boolean    New user or not.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "isNewUser": false,
  "resources": [
    {
      "cloudServiceType": "hws.service.type.waf",
      "expireTime": null,
      "region": "",
      "relativeType": 1,
      "resourceId": "71f5de5f03414225b79be43ee3dc6bae",
      "resourceSize": null,
      "resourceSpecCode": "waf.payperuse.domain",
      "resourceType": "hws.resource.type.waf.payperusedomain",
      "status": 0,
      "timestamp": 1782803324297
    },
    {
      "cloudServiceType": "hws.service.type.waf",
      "expireTime": null,
      "region": "",
      "relativeType": 1,
      "resourceId": "eb0760007a0b43fd9e445f5ce810f4c4",
      "resourceSize": null,
      "resourceSpecCode": "waf.payperuse.request",
      "resourceType": "hws.resource.type.waf.payperuserequest",
      "status": 0,
      "timestamp": 1782803324297
    },
    {
      "cloudServiceType": "hws.service.type.waf",
      "expireTime": null,
      "region": "",
      "relativeType": 1,
      "resourceId": "6cae8a4d8074499d8c3bda687d63c4f9",
      "resourceSize": null,
      "resourceSpecCode": "waf.payperuse.rule",
      "resourceType": "hws.resource.type.waf.payperuserule",
      "status": 0,
      "timestamp": 1782803324297
    }
  ],
  "type": 22
}
```
### Error response example (HTTP 400)

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 401)

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
