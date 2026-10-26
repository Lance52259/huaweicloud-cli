# ListConfigurationDictionaries

This API is used to query dictionary information.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `GET /v1/{{project_id}}/configurations/dictionaries`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    required    string    header    Current language.
  --dict_key
    optional    string    query    Dictionary key.
  --is_built_in
    optional    boolean    query    Whether the dictionary data is built-in. **true**: built-in; **false**: custom.
  --level
    optional    string    query    [S1, S2, S3, S4] is used only in the **QUAD_CLOUD** scenario.
  --limit
    optional    integer    query    Returned data volume for pagination query.
  --offset
    optional    integer    query    Start offset for pagination query.
  --scene
    optional    string    query    Dictionary application scenario. The value is **ALERT** for alerts and **QUAD_CLOUD** for graded clouds.
  --scope
    optional    string    query    Application domain of the dictionary.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SecMaster ListConfigurationDictionaries/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster ListConfigurationDictionaries/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "dict_key": "value",
    "is_built_in": true,
    "level": "value",
    "limit": 1,
    "offset": 1,
    "scene": "value",
    "scope": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SecMaster ListConfigurationDictionaries/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  success_list.[N].id
    string    uuid
  success_list.[N].version
    string    Version number.
  success_list.[N].dict_id
    string    Dictionary ID.
  success_list.[N].dict_key
    string    Dictionary key.
  success_list.[N].dict_code
    string    Dictionary code.
  success_list.[N].dict_val
    string    Dictionary value.
  success_list.[N].dict_pkey
    string    Parent key associated with the dictionary.
  success_list.[N].dict_pcode
    string    Parent code associated with the dictionary.
  success_list.[N].create_time
    string    Creation time.
  success_list.[N].update_time
    string    Update time.
  success_list.[N].publish_time
    string    Release time.
  success_list.[N].scope
    string    Domain the dictionary belongs to.
  success_list.[N].description
    string    Dictionary description.
  success_list.[N].extension_field
    object    Additional field.
  success_list.[N].project_id
    string    **Definition**
    Project ID, which is used to specify the project that a resource belongs to. You can query the resources of a project by project ID. You can obtain the project ID from the API or console. [Obtaining the Project ID](secmaster_03_0014.xml)
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  success_list.[N].language
    string    Current language.
  failed_list.[N].id
    string    uuid
  failed_list.[N].version
    string    Version number.
  failed_list.[N].dict_id
    string    Dictionary ID.
  failed_list.[N].dict_key
    string    Dictionary key.
  failed_list.[N].dict_code
    string    Dictionary code.
  failed_list.[N].dict_val
    string    Dictionary value.
  failed_list.[N].dict_pkey
    string    Parent key associated with the dictionary.
  failed_list.[N].dict_pcode
    string    Parent code associated with the dictionary.
  failed_list.[N].create_time
    string    Creation time.
  failed_list.[N].update_time
    string    Update time.
  failed_list.[N].publish_time
    string    Release time.
  failed_list.[N].scope
    string    Domain the dictionary belongs to.
  failed_list.[N].description
    string    Dictionary description.
  failed_list.[N].extension_field
    object    Additional field.
  failed_list.[N].project_id
    string    **Definition**
    Project ID, which is used to specify the project that a resource belongs to. You can query the resources of a project by project ID. You can obtain the project ID from the API or console. [Obtaining the Project ID](secmaster_03_0014.xml)
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  failed_list.[N].language
    string    Current language.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "failed_list": [
    {
      "create_time": "2024-04-26T16:08:09Z+0800",
      "description": "Alert",
      "dict_code": "Open",
      "dict_id": 1,
      "dict_key": "alert_comments",
      "dict_pcode": "Open",
      "dict_pkey": "alert_comments",
      "dict_val": "Open",
      "id": "02421dc8-6c80-48ed-a705-0f149f8abb77",
      "language": "zh",
      "project_id": "15645*****************341da6",
      "publish_time": "2024-04-26T16:08:09Z+0800",
      "scope": "ALERT",
      "update_time": "2024-04-26T16:08:09Z+0800",
      "version": "1.0.0"
    }
  ],
  "success_list": [
    {
      "create_time": "2024-04-26T16:08:09Z+0800",
      "description": "Alert",
      "dict_code": "Open",
      "dict_id": 1,
      "dict_key": "alert_comments",
      "dict_pcode": "Open",
      "dict_pkey": "alert_comments",
      "dict_val": "Open",
      "id": "02421dc8-6c80-48ed-a705-0f149f8abb77",
      "language": "zh",
      "project_id": "15645*****************341da6",
      "publish_time": "2024-04-26T16:08:09Z+0800",
      "scope": "ALERT",
      "update_time": "2024-04-26T16:08:09Z+0800",
      "version": "1.0.0"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
