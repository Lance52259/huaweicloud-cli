# ListSqlPlanAction

This API is used to query the binding status of a SQL execution plan.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/sql/{{node_id}}/plans/query`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    **Definition**:
    Language.
    **Constraints**:
    N/A
    **Range**:
    - zh-cn
    - en-us
    **Default Value**:
    en-us
  --instance_id
    required    string    path    **Definition**:
    Instance ID, this parameter is the unique identifier for the instance created by the user.
    **Constraints**:
    N/A
    **Range**:
    Can only consist of English letters and numbers, with a length of 36 characters.
    **Default Value**:
    N/A
  --node_id
    required    string    path    **Definition**:
    Node ID. Obtain the node ID by referring to [Querying the Components of a DB Instance](#EN-US_TOPIC_0000001977546474).
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --offset
    required    string    body    **Definition**:
    Index offset.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --page_size
    required    string    body    **Definition**:
    Number of SQL execution plans displayed on each page.
    **Constraints**:
    N/A
    **Range**:
    An integer ranging from 1 to 100.
    **Default Value**:
    N/A
  --sql_id
    required    string    body    **Definition**:
    SQL ID.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforopenGauss ListSqlPlanAction --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforopenGauss ListSqlPlanAction --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "offset": "value",
    "page_size": "value",
    "sql_id": "value"
  },
  "path": {
    "instance_id": "value",
    "node_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDBforopenGauss ListSqlPlanAction --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    **Definition**:
    Total number of SQL execution plans.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  sql_plan_bind_state_list.[N].outline
    string    **Definition**:
    Outline of the current plan.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  sql_plan_bind_state_list.[N].cost
    string    **Definition**:
    Cost of the SQL execution plan.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  sql_plan_bind_state_list.[N].status
    string    **Definition**:
    Binding status.
    **Constraints**:
    N/A
    **Range**:
    bind: The SQL execution plan is bound.  drop: The SQL execution plan is unbound.
    **Default Value**:
    N/A
  sql_plan_bind_state_list.[N].sql_hash
    string    **Definition**:
    Hash value of the SQL text.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  sql_plan_bind_state_list.[N].plan_id
    string    **Definition**:
    SQL execution plan ID.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "sql_plan_bind_state_list": [
    {
      "cost": "84178.87",
      "outline": "begin_outline_data\nuse_hash_agg(@\"sel$1\")\nNestLoop(@\"sel$1\" root.store_sales@\"sel$1\" root.store_returns@\"sel$1\" root.store@\"sel$1\" root.customer@\"sel$1\" root.promotion@\"sel$1\" root.ad2@\"sel$1\" root.item@\"sel$1\")\nLeading(@\"sel$1\" ((((((root.store_sales@\"sel$1\" root.store_returns@\"sel$1\") root.store@\"sel$1\") root.customer@\"sel$1\") root.promotion@\"sel$1\") root.ad2@\"sel$1\") root.item@\"sel$1\"))\nNestLoop(@\"sel$1\" root.store_sales@\"sel$1\" root.store_returns@\"sel$1\" root.store@\"sel$1\" root.customer@\"sel$1\" root.promotion@\"sel$1\" root.ad2@\"sel$1\")\nLeading(@\"sel$1\" (((((root.store_sales@\"sel$1\" root.store_returns@\"sel$1\") root.store@\"sel$1\") root.customer@\"sel$1\") root.promotion@\"sel$1\") root.ad2@\"sel$1\"))\nNestLoop(@\"sel$1\" root.store_sales@\"sel$1\" root.store_returns@\"sel$1\" root.store@\"sel$1\" root.customer@\"sel$1\" root.promotion@\"sel$1\")\nLeading(@\"sel$1\" ((((root.store_sales@\"sel$1\" root.store_returns@\"sel$1\") root.store@\"sel$1\") root.customer@\"sel$1\") root.promotion@\"sel$1\"))\nNestLoop(@\"sel$1\" root.store_sales@\"sel$1\" root.store_returns@\"sel$1\" root.store@\"sel$1\" root.customer@\"sel$1\")\nLeading(@\"sel$1\" (((root.store_sales@\"sel$1\" root.store_returns@\"sel$1\") root.store@\"sel$1\") root.customer@\"sel$1\"))\nNestLoop(@\"sel$1\" root.store_sales@\"sel$1\" root.store_returns@\"sel$1\" root.store@\"sel$1\")\nLeading(@\"sel$1\" ((root.store_sales@\"sel$1\" root.store_returns@\"sel$1\") root.store@\"sel$1\"))\nHashJoin(@\"sel$1\" root.store_sales@\"sel$1\" root.store_returns@\"sel$1\")\nLeading(@\"sel$1\" (root.store_sales@\"sel$1\" root.store_returns@\"sel$1\"))\nTableScan(@\"sel$1\" root.store_sales@\"sel$1\")\nIndexOnlyScan(@\"sel$1\" root.store_returns@\"sel$1\" store_returns_pkey)\nIndexScan(@\"sel$1\" root.store@\"sel$1\" store_pkey)\nNestLoop_Index(@\"sel$1\" root.store@\"sel$1\", (root.store_sales@\"sel$1\"))\nIndexScan(@\"sel$1\" root.customer@\"sel$1\" customer_pkey)\nNestLoop_Index(@\"sel$1\" root.customer@\"sel$1\", (root.store_sales@\"sel$1\"))\nIndexOnlyScan(@\"sel$1\" root.promotion@\"sel$1\" promotion_pkey)\nNestLoop_Index(@\"sel$1\" root.promotion@\"sel$1\", (root.store_sales@\"sel$1\"))\nIndexScan(@\"sel$1\" root.ad2@\"sel$1\" customer_address_pkey)\nNestLoop_Index(@\"sel$1\" root.ad2@\"sel$1\", (root.customer@\"sel$1\"))\nIndexScan(@\"sel$1\" root.item@\"sel$1\" item_pkey)\nNestLoop_Index(@\"sel$1\" root.item@\"sel$1\", (root.store_sales@\"sel$1\"))\nversion(\"1.0.0\")\nend_outline_data",
      "plan_id": "378071839",
      "sql_hash": "400834521",
      "status": "bind"
    }
  ],
  "total": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
