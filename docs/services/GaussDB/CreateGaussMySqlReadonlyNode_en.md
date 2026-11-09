# CreateGaussMySqlReadonlyNode

This API is used to create a read replica.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/nodes/enlarge`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language.
  --instance_id
    required    string    path    Instance ID, which is compliant with the UUID format.
  --priorities.[N]
    required    array<integer>    body    Failover priority of a read replica.
    
    Failover priority ranges from 1 for the first priority to 16 for the last priority. This priority determines the order in which read replicas are promoted when recovering from a primary node failure. Read replicas with the same priority have a same probability of being promoted to the new primary node. Up to nine read replicas can be configured with a failover priority, and the default priority of the remaining read replicas is **-1**, indicating these read replicas cannot be promoted to primary. You can change the failover priority of read replicas.
  --availability_zones.[N]
    optional    array<string>    body    AZ. You can specify an AZ to create a read replica. If this parameter is not specified, an AZ is automatically assigned by default.
    
    To obtain the value, see the key **availability_zone** in **az_status** in [Querying Database Specifications] (https://support.huaweicloud.com/intl/en-us/api-taurusdb/ShowGaussMySqlFlavors.html).
    
    Note: Creating a read replica in a specified AZ may fail due to insufficient resources.
  --charge_mode
    optional    string    body    **Definition**
    
    Billing mode.
    
    **Constraints**
    
    This parameter is valid only for yearly/monthly instances.
    
    **Range**
    
    - **prePaid**: yearly/monthly billing
    - **postPaid**: pay-per-use billing.
    
    **Default Value**
    
    prePaid
  --is_auto_pay
    optional    string    body    Whether the order will be automatically paid after yearly/monthly instances are created. This parameter does not affect the payment method of automatic renewal.
    
    - **true** (default value): The order will be automatically paid.
    - **false**: The order will be manually paid.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDB CreateGaussMySqlReadonlyNode --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB CreateGaussMySqlReadonlyNode --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "availability_zones": [
      {}
    ],
    "charge_mode": "prePaid",
    "is_auto_pay": "string",
    "priorities": [
      {}
    ]
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDB CreateGaussMySqlReadonlyNode --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  instance_id
    string    Instance ID.
  node_names.[N]
    array<string>    Node name list.
  job_id
    string    Read replica creation task ID.
    
    This parameter is returned only when pay-per-use read replicas are created.
  order_id
    string    Order ID. This parameter is returned when yearly/monthly read replicas are created.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "instance_id": "ba62a0b83a1b42bfab275829d86ac0fdin07",
  "job_id": "dff1d289-4d03-4942-8b9f-463ea07c000d",
  "node_names": [
    "gauss-ccf5_node03",
    "gauss-ccf5_node04"
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
