# ListPluginInfoList

This API is used to query information about supported add-ons.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/plugins`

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
  --limit
    optional    integer    query    **Definition**:
    Number of records returned by a query. For example, if this parameter is set to 10, a maximum of 10 records can be displayed.
    **Constraints**:
    N/A
    **Range**:
    [1,100]
    **Default Value**:
    100
  --offset
    optional    integer    query    **Definition**:
    Index offset. The query starts from the next piece of data indexed by this parameter. For example, if this parameter is set to 1 and limit is set to 10, only the 2nd to 11th records are displayed.
    **Constraints**:
    N/A
    **Range**:
    [0, 2147483647]
    **Default Value**:
    0: The query starts from the first data record.
  --plugin_name
    optional    string    query    **Definition**:
    Add-on package name.
    **Constraints**:
    N/A
    **Range**:
    postgis: PostGIS is a geographic information system (GIS) add-on developed by SuperMap. It enhances geospatial data storage and management, supports 2D/3D integrated spatial data storage, and provides advanced GIS features to standard relational databases.
    **Default Value**:
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforopenGauss ListPluginInfoList --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforopenGauss ListPluginInfoList --skeleton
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
    "limit": 1,
    "offset": 1,
    "plugin_name": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDBforopenGauss ListPluginInfoList --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_count
    integer    **Definition**:
    Total number of flavors that can be changed for an instance.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  plugins.[N].plugin_name
    string    **Definition**:
    Plug-in package name.
    **Constraints**:
    N/A
    **Range**:
    postgis: PostGIS is a geographic information system (GIS) add-on developed by SuperMap. It enhances geospatial data storage and management, supports 2D/3D integrated spatial data storage, and provides advanced GIS features to standard relational databases.
    **Default Value**:
    N/A
  plugins.[N].installed
    boolean    **Definition**:
    Whether the plug-in is installed.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  plugins.[N].port
    string    **Definition**:
    Database port number.
    **Constraints**:
    N/A
    **Range**:
    The GaussDB database port is from 1024 to 39998 (excluding the following which are occupied by the system and cannot be used: 2378, 2379, 2380, 4999, 5000, 5999, 6000, 6001, 8097, 8098, 20049, 20050, 21731, and 21732).
    **Default Value**:
    N/A
  plugins.[N].plugin_version
    string    **Definition**:
    Plug-in version.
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
  "plugins": [
    {
      "installed": false,
      "plugin_name": "postgis"
    },
    {
      "installed": false,
      "plugin_name": "MetaOQL"
    }
  ],
  "total_count": 2
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
