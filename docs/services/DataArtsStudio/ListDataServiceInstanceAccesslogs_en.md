# ListDataServiceInstanceAccesslogs

This API is used to query the access logs of a DataArts DataService cluster.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `GET /v1/{{project_id}}/service/instances/{{instance_id}}/accesslog`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    required    string    header    Workspace ID. For details about how to obtain the workspace ID, see [Instance ID and Workspace ID](dataartsstudio_02_0350.xml).
  --Dlm-Type
    optional    string    header    Specifies the version type of the data service. The value can be SHARED or EXCLUSIVE.
  --instance_id
    required    string    path    Indicates the cluster ID.
  --is_api
    optional    boolean    query    Specifies whether to query API access logs. The value true indicates that API access logs are queried, and the value false indicates that application access logs are queried.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DataArtsStudio ListDataServiceInstanceAccesslogs --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio ListDataServiceInstanceAccesslogs --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "is_api": true
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DataArtsStudio ListDataServiceInstanceAccesslogs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  number
    integer    Number of access logs.
  records.[N].id
    string    Indicates the cluster ID.
  records.[N].request_id
    string    Request ID.
  records.[N].api_id
    string    API ID.
  records.[N].api_name
    string    Specifies the API name.
  records.[N].app_id
    string    Indicates the app ID.
  records.[N].app_name
    string    Indicates the app name.
  records.[N].access_time
    integer    Time of visit.
  records.[N].duration
    integer    Access duration.
  records.[N].status_code
    string    Status code.
  records.[N].error_code
    string    Indicates the error code.
  records.[N].error_message
    string    Error information.
  records.[N].detail
    string    Log details.
  records.[N].in_flow_size
    integer    Enter the traffic volume.
  records.[N].out_flow_size
    integer    Output traffic volume.
  records.[N].out_total_size
    integer    Number of output data records.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "number": 1,
  "records": [
    {
      "access_time": "1720440166661",
      "api_id": "71a96065c1e0bf11d0914c0658951246",
      "api_name": "iam_post_query",
      "app_id": null,
      "app_name": null,
      "detail": "__________Verification information________\nAPI authentication verification: completed.\nApp authentication verification: completed.\nAccess permission authentication: completed.\n\n___________Parameter information__________\n[path parameter]:\n\n[header parameter]:\nx-language : en-us\naccept : */*\n\n[query  parameter]:\na : 1\n[body  parameter]:\n\n______________SQL information_______________\nSELECT \"bt_col1\" AS \"bt_col1\",\"bt_col2\" AS \"bt_col2\",\"coll\" AS \"coll\",\"bool\" AS \"bool\",\"dfgh\" AS \"dfgh\",\"dai\" AS \"dai\",\"b1\" AS \"b1\",\"b2\" AS \"b2\",\"ct_col1\" AS \"ct_col1\",\"id\" AS \"id\",\"col2\" AS \"col2\",\"col1\" AS \"col1\",\"ct_col6\" AS \"ct_col6\",\"a\" AS \"a\",\"ct_col7\" AS \"ct_col7\",\"b\" AS \"b\",\"ct_col8\" AS \"ct_col8\",\"c\" AS \"c\",\"ct_col9\" AS \"ct_col9\",\"set\" AS \"set\",\"ct_col2\" AS \"ct_col2\",\"d\" AS \"d\",\"ct_col3\" AS \"ct_col3\",\"ct_col4\" AS \"ct_col4\",\"ct_col5\" AS \"ct_col5\",\"m\" AS \"m\",\"a1\" AS \"a1\",\"dfga\" AS \"dfga\",\"bt_col31\" AS \"bt_col31\",\"bt_col11\" AS \"bt_col11\",\"vbg\" AS \"vbg\",\"da\" AS \"da\",\"bt_col3\" AS \"bt_col3\",\"bt_col4\" AS \"bt_col4\" FROM \"public\".\"dws_all_char_type\" WHERE \"a\" = 1 limit 100 offset 0\n\n",
      "duration": 33,
      "error_code": null,
      "error_message": null,
      "id": "00006e83b668b67defff1259962909740634112",
      "in_flow_size": 14051,
      "out_flow_size": 416,
      "out_total_size": 5,
      "request_id": "1259962909740634112",
      "status_code": "200"
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DLS.1000",
  "error_msg": "process failed"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
