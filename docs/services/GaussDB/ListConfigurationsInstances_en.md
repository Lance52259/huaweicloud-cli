# ListConfigurationsInstances

This API is used to query instances that a parameter template can be applied to.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `GET /v3/{{project_id}}/configurations/{{configuration_id}}/applicable-instances`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type. The default value is **en-us**.
    **Range**
    - en-us
    - zh-cn
  --configuration_id
    required    string    path    Parameter template ID.
    
    To obtain the value, see [Querying Parameter Templates] (https://support.huaweicloud.com/intl/en-us/api-taurusdb/ListGaussMySqlConfigurations.html).
    
    After the request is processed, the value of **id** in the response body is the value of **configuration_id**.
  --limit
    optional    integer    query    Number of records returned by a query. The default value is **100**. The value must be a positive integer ranging from **1** to **100**.
  --offset
    optional    integer    query    Index offset. If **offset** is set to *N*, the resource query starts from the *N*+1 piece of data. The value is **0** by default, indicating that the query starts from the first piece of data. The value cannot be a negative number.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDB ListConfigurationsInstances --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB ListConfigurationsInstances --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "configuration_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDB ListConfigurationsInstances --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  instances.[N].instance_id
    string    Instance ID.
  instances.[N].instance_name
    string    Instance name.
  total_count
    integer    Number of instances that the parameter template can be applied to.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "instances": [
    {
      "instance_id": "75e1935142974ca685357dc784626f22in07",
      "instance_name": "gauss-ff14-hll"
    },
    {
      "instance_id": "cf72c31a689c40b7883c355a0bb5cc1din07",
      "instance_name": "tst-bbbnew"
    },
    {
      "instance_id": "4a99fbae95df43648281cdd9e269c1c7in07",
      "instance_name": "gauss-62d8"
    },
    {
      "instance_id": "fb6244dc9b1443b7ad0aae81283d5d28in07",
      "instance_name": "gauss-test-1"
    },
    {
      "instance_id": "2260da7e105e485ebc9c060c1663d89ain07",
      "instance_name": "gauss-f4c6-cx"
    },
    {
      "instance_id": "1cf7357f931448f89229de664c114d05in07",
      "instance_name": "gauss-wry-0710-3"
    },
    {
      "instance_id": "5280b1a667d142378fe28816afb2e4b8in07",
      "instance_name": "taurus_WAkJSzVy"
    },
    {
      "instance_id": "56c6924923804259a1b15b846c6b4bf1in07",
      "instance_name": "tck-update3"
    },
    {
      "instance_id": "72a8f4287e04427985087795825fcddain07",
      "instance_name": "critBack"
    },
    {
      "instance_id": "c5df1dec75ed48ab85fe52c72ba784bbin07",
      "instance_name": "gauss-f873-cx"
    }
  ],
  "total_count": 10
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
