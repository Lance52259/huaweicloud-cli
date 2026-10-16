# ShowSubscriptionInfo

This API is used to query your subscriptions to cloud and dedicated WAF instances billed on a yearly/monthly or pay-per-use basis.

- Service: WAF (WAF)
- API Version: v1
- Request: `GET /v1/{{project_id}}/waf/subscription`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
```

## Examples

```bash
hcloud WAF ShowSubscriptionInfo --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  type
    integer    **Definition**
    Cloud mode edition.
    **Range**
     - **-2**: frozen
     - **-1**: not subscribed
     - **2**: standard edition
     - **3**: professional edition
     - **4**: enterprise edition
     - **7**: starter edition
     - **22**: pay-per-use edition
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
    boolean    **Definition**
    Whether the user is a new user.
    **Range**
    N/A
  premium.purchased
    boolean    **Definition**
    Whether to enable the dedicated mode
    **Range**
    N/A
  premium.total
    integer    **Definition**
    Number of dedicated instances, including ELB instances.
    **Range**
    N/A
  premium.elb
    integer    **Definition**
    Number of ELB instances
    **Range**
    N/A
  premium.dedicated
    integer    **Definition**
    Number of dedicated WAF instances
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "isNewUser": false,
  "premium": {
    "dedicated": 8,
    "elb": 0,
    "purchased": true,
    "total": 8
  },
  "resources": [
    {
      "cloudServiceType": "hws.service.type.waf",
      "expireTime": "2022-12-07T15:59:59Z",
      "resourceId": "d2759a06ed844b9c9837bb76326ca656",
      "resourceSize": null,
      "resourceSpecCode": "waf.enterprise",
      "resourceType": "hws.resource.type.waf",
      "status": 0
    },
    {
      "cloudServiceType": "hws.service.type.waf",
      "expireTime": "2022-12-07T15:59:59Z",
      "resourceId": "6a5a4b06dbcd4cc5be6ff88bcd988046",
      "resourceSize": 5,
      "resourceSpecCode": "waf.expack.rule.enterprise",
      "resourceType": "hws.resource.type.waf.rule",
      "status": 0
    },
    {
      "cloudServiceType": "hws.service.type.waf",
      "expireTime": "2022-12-07T15:59:59Z",
      "resourceId": "a9202ca8704740b6a1e0481c80bd4255",
      "resourceSize": 10,
      "resourceSpecCode": "waf.expack.domain.enterprise",
      "resourceType": "hws.resource.type.waf.domain",
      "status": 0
    }
  ],
  "type": 3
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
