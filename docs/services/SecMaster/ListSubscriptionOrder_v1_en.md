# ListSubscriptionOrder

This API is used to query details about a subscribed resource. Note that the **purchase**, **usage**, and **smn** parameters are mutually exclusive. Only one request parameter can be matched at a time. The priority is as follows: **smn** > **usage** > **purchase**.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `GET /v1/{{project_id}}/subscriptions/orders`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    required    string    header    Current language.
  --limit
    optional    integer    query    Number of SMN subscriptions.
  --offset
    optional    integer    query    SMN subscription offset.
  --page
    optional    string    query    Resource details in an order. **DEFAULT**: default value. It returns the list of enabled resources, excluding the package. **PURCHASE**: returns the number of ECSs under the tenant name based on what is returned by **DEFAULT**. **RESOURCE_LIST**: returns the package list based on what is returned by **DEFAULT**. **USAGE**: returns resource usage information. **SMN**: returns the list of subscribed SMN topics.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SecMaster ListSubscriptionOrder/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster ListSubscriptionOrder/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "page": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SecMaster ListSubscriptionOrder/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  csb_version
    string    The service edition in use. The value can be **BASIC** (basic edition), **STANDARD** (standard edition), **PROFESSIONAL** (professional edition), or **NA** (no edition). The value is case-insensitive.
  ecs_count
    integer    Number of ECSs. This value is returned only when the request parameter **purchase** is set to **true**. Otherwise, the value is **0**.
  resources.[N].resource_id
    string    Resource ID.
  resources.[N].resource_type_name
    string    Resource name.
  resources.[N].resource_size
    integer    Resource specifications.
  resources.[N].cloud_service
    string    Order source. The default value is **SecMaster**.
  resources.[N].resource_type
    string    Resource type.
  resources.[N].resource_spec_code
    string    Resource specification code.
  resources.[N].to_period
    boolean    Whether the billing mode for the current resource can be changed from pay-per-use to yearly/monthly.
  resources.[N].create_time
    integer    Creation timestamp.
  resources.[N].update_time
    integer    Update timestamp.
  resources.[N].expire_time
    integer    Expiration timestamp. This field is available only for pay-per-use resources.
  resources.[N].resource_status
    integer    Resource status. Currently, only resources that are running properly are returned, and the status value is 0.
  resources.[N].order_id
    string    Order ID. This field is available only for yearly/monthly resources.
  resources.[N].charging_mode
    string    Billing mode. Currently, the options are yearly/monthly (**PREPAID**) and pay-per-use (**POSTPAID**). The value is case-insensitive.
  resources.[N].tag_list.[N].key
    string    Key.
    A maximum of 36 characters are allowed. Only letters, digits, hyphens (-), and underscores (_) are allowed.
  resources.[N].tag_list.[N].value
    string    Value. A tag value is a string of up to 43 characters and can contain letters (A-Z and a-z), digits (0-9), periods (.), hyphens (-), underscores (_), and Unicode characters (\u4E00-\u9FFF). It can be an empty string.
  resources.[N].tag_list.[N].create_time
    integer    Creation timestamp.
  resources.[N].tag_list.[N].update_time
    integer    Update timestamp.
  resources.[N].usages.[N].unit
    string    Usage unit. The options are **OPS**, ** MB**, and **GB**.
  resources.[N].usages.[N].resource_type_name
    string    Resource type name.
  resources.[N].usages.[N].source_resource_spec_code
    string    Source resource specification code.
  resources.[N].usages.[N].resource_spec_code
    string    Source resource specification code.
  resources.[N].usages.[N].source_type
    string    Source resource type code.
  resources.[N].usages.[N].used_percent
    number    Usage percentage.
  resources.[N].usages.[N].quota
    number    Total quota.
  resources.[N].usages.[N].used
    number    Used quota.
  resources.[N].usages.[N].free
    number    Available quota.
  subscription_count
    integer    Number of topic subscriptions. This field is returned when the request parameter **smn** is set to **true**.
  subscriptions.[N].owner
    string    Tenant project ID.
  subscriptions.[N].endpoint
    string    Subscription endpoint.
  subscriptions.[N].protocol
    string    Endpoint protocol, for example, HTTPS, SMS, EMAIL, and HTTP.
  subscriptions.[N].subscription_urn
    string    Subscription URN.
  subscriptions.[N].topic_urn
    string    URN of the subscription topic.
  subscriptions.[N].status
    integer    Subscription status.
    **0**: unconfirmed
    **1**: confirmed
    **2**: confirmation not required
    **3**: confirmation canceled
    **4**: deleted
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "csb_version": "PROFESSIONAL",
  "ecs_count": 12,
  "resources": [
    {
      "charging_mode": "PREPAID",
      "cloud_service": "SecMaster,",
      "create_time": 1765349400000,
      "expire_time": 1796885400000,
      "order_id": "CS2510212051NLDL4",
      "resource_id": "c9528aa2-d593-11f0-a34e-fa163e798915",
      "resource_size": 2,
      "resource_spec_code": "csb.professional",
      "resource_status": 0,
      "resource_type": "xxx.resource.type.secmaster.typical",
      "resource_type_name": "SecMaster Professional",
      "tag_list": [
        {
          "create_time": 1765349400000,
          "key": "dept",
          "update_time": 1765349400000,
          "value": "dev"
        }
      ],
      "to_period": false,
      "update_time": 1765349400000,
      "usages": [
        {
          "free": 80,
          "quota": 100,
          "resource_spec_code": "soar.action",
          "resource_type_name": "SecMaster Professional-Security Orchestration",
          "source_resource_spec_code": "csb.professional",
          "source_type": "xxx.resource.type.csb.professional",
          "unit": "OPS",
          "used": 20,
          "used_percent": 0.2
        }
      ]
    }
  ],
  "subscription_count": 1,
  "subscriptions": [
    {
      "endpoint": "maizhelun@xxx.com",
      "owner": "7bae9770eb3a47d3ba4759a88e4b748d",
      "protocol": "email",
      "status": 1,
      "subscription_urn": "urn:smn:demo-region:7bae9770eb3a47d3ba4759a88e4b748d:test-topic-abc:d4b4f367adf9420abc03736391069934",
      "topic_urn": "urn:smn:demo-region:7bae9770eb3a47d3ba4759a88e4b748d:test-topic-abc"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
