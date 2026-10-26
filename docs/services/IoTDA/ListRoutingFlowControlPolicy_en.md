# ListRoutingFlowControlPolicy

This API is used by an application to query a list of data forwarding flow control policies configured on the IoT platform.

- Service: IoTDA (IoTDA)
- API Version: v5
- Request: `GET /v5/iot/{{project_id}}/routing-rule/flowcontrol-policy`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --Instance-Id
    optional    string    header    **Parameter description**: Instance ID. This parameter is required only when the API is called from the management plane in the physical multi-tenant scenario. You can log in to the IoTDA console and choose **Overview** in the navigation pane to view the instance ID.
  --limit
    optional    integer    query    **Parameter description**: Number of records to display on each page. By default, 10 records are displayed on each page. A maximum of 50 records can be displayed on each page.
    **Value**: The value is an integer ranging from 1 to 50. The default value is **10**.
  --marker
    optional    string    query    **Parameter description**: ID of the last record in the previous query. The value is returned by the platform during the previous query. Records are queried in descending order of record IDs (the **marker** value). A newer record will have a larger ID. If **marker** is specified, only the records whose IDs are smaller than **marker** are queried. If **marker** is not specified, the query starts from the record with the largest ID, that is, the latest record. If all data needs to be queried in sequence, this parameter must be filled with the value of **marker** returned in the last query response each time.
    **Value**: The value is a string of 24 hexadecimal characters. The default value is **ffffffffffffffffffffffff**.
  --offset
    optional    integer    query    **Parameter description**: If **offset** is set to *N*, the query starts from the *N+1* record after the last record in the previous query. The value is an integer ranging from 0 to 500. The default value is **0**. If **offset** is set to **0**, the output starts from the first record after the last record in the previous query. - To ensure API performance, you can use this parameter together with **marker** to turn pages. For example, if there are 50 records on each page, you can directly specify **offset** to jump to the specified page within page 1 and 11. If you want to view records displayed on pages 12 to 22, you need to use the **marker** value returned on page 11 as the **marker** value for the next query.
    **Value**: The value is an integer ranging from 0 to 500. The default value is **0**.
  --policy_name
    optional    string    query    **Parameter description**: Name of a data flow control policy.
    **Value**: The value can contain a maximum of 256 characters. Only letters, digits, and special characters (_?'#().,&%@!-) are allowed.
  --scope
    optional    string    query    **Parameter description**: Scope of a flow control policy. If this parameter is not carried, flow control policies in all scopes are queried. If this parameter is set to **USER**, tenant-level flow control policies are queried. If this parameter is set to **CHANNEL**, forwarding channel-level flow control policies are queried. If this parameter is set to **RULE**, forwarding rule-level flow control policies are queried. If this parameter is set to **ACTION**, the forwarding action-level flow control policy is queried.
  --scope_value
    optional    string    query    **Parameter description**: Additional value of the flow control policy scope.
    If **scope** is not specified or is set to **USER**, this parameter can be left empty to query tenant-level flow control policies.
    If **scope** is set to **CHANNEL** and this parameter is not carried, the policies applied to all forwarding channels are queried. If this parameter is carried, the policy applied to the specified channel is queried. ** Value range**: **HTTP_FORWARDING**, **DIS_FORWARDING**, **OBS_FORWARDING**, **AMQP_FORWARDING**, and **DMS_KAFKA_FORWARDING**.
    If **scope** is set to **RULE** and this parameter is not carried, the policies applied to all forwarding rules are queried. If this parameter is carried, the policy applied to the specified rule is queried.
    If **scope** is set to **ACTION** and this parameter is not carried, the policies applied to all forwarding actions are queried. If this parameter is carried, the policy applied to the specified action is queried.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IoTDA ListRoutingFlowControlPolicy --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IoTDA ListRoutingFlowControlPolicy --skeleton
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
    "marker": "value",
    "offset": 1,
    "policy_name": "value",
    "scope": "value",
    "scope_value": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud IoTDA ListRoutingFlowControlPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  flowcontrol_policies.[N].policy_id
    string    **Parameter description**: ID of the flow control policy. The value of this parameter is unique and is allocated by the platform during policy creation.
  flowcontrol_policies.[N].policy_name
    string    **Parameter description**: Name of a data flow control policy.
    **Value**: The value can contain a maximum of 256 characters. Only letters, digits, and special characters (_?'#().,&%@!-) are allowed.
  flowcontrol_policies.[N].description
    string    **Parameter description**: Description of a custom data transfer flow control policy.
    **Value**: The value can contain a maximum of 256 characters. Only letters, digits, and special characters (_?'#().,&%@!-) are allowed.
  flowcontrol_policies.[N].scope
    string    **Parameter description**: Scope of a flow control policy.
    **Options**:
    - **USER**: tenant-level flow control policy
    - **CHANNEL**: forwarding channel-level flow control policy
    - **RULE**: forwarding rule-level flow control policy
    - **ACTION**: forwarding action-level flow control policy
  flowcontrol_policies.[N].scope_value
    string    **Parameter description**: Additional value of the flow control policy scope.
    If **scope** is set to **USER**, this parameter is optional, indicating tenant-level flow control.
    If **scope** is set to **CHANNEL**, this parameter can be set to **HTTP_FORWARDING**, **DIS_FORWARDING**, **OBS_FORWARDING**, **AMQP_FORWARDING**, or **DMS_KAFKA_FORWARDING**.
    If **scope** is set to **RULE**, set this parameter to the corresponding rule ID.
    If **scope** is set to **ACTION**, set this parameter to the corresponding action ID.
  flowcontrol_policies.[N].limit
    integer    **Parameter description**: Flow control size for data forwarding. The value is an integer ranging from 1 to 1000, in TPS. The default value is **1000**.
  count
    integer    Total number of records that meet the filter criteria.
  marker
    string    ID of the last record in this query, which can be used in the next query.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 10,
  "flowcontrol_policies": [
    {
      "description": "description",
      "limit": 10,
      "policy_id": "adadd5cb-6383-4b5b-a65c-f8c92fdf3c34",
      "policy_name": "policyName",
      "scope": "CHANNEL",
      "scope_value": "HTTP_FORWARDING"
    }
  ],
  "marker": "5c90fa7d3c4e4405e8525079"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
