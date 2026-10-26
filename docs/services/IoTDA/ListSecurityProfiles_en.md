# ListSecurityProfiles

This API is used by an application to query the list of security situation awareness configurations.

- Service: IoTDA (IoTDA)
- API Version: v5
- Request: `GET /v5/iot/{{project_id}}/security-profiles`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --Instance-Id
    optional    string    header    **Parameter description**: instance ID. This parameter is required only when the API is called from the management plane in the physical multi-tenant scenario. Log in to the IoTDA console and choose **Overview** in the navigation pane to check the instance ID.
  --Sp-Auth-Token
    optional    string    header    SP user token. Call the IoBPS service to obtain.
  --limit
    optional    integer    query    **Parameter description**: number of records to display on each page.
    **Value**: The value is an integer ranging from 1 to 50. The default value is **10**.
  --marker
    optional    string    query    **Parameter description**: ID of the last record in the previous query. The value is returned by the platform during the previous query. Records are queried in descending order of record IDs (the **marker** value). A newer record will have a larger ID. If **marker** is specified, only the records whose IDs are smaller than **marker** are queried. If **marker** is not specified, the query starts from the record with the largest ID, that is, the latest record. If all data needs to be queried in sequence, this parameter must be filled with the value of **marker** returned in the last query response each time.
    **Value**: The value must contain 24 hexadecimal characters. The default value is **ffffffffffffffffffffffff**.
  --offset
    optional    integer    query    **Parameter description**: If **offset** is set to *N*, the query starts from the *N+1* record after the last record in the previous query. If **offset** is set to **0**, the output starts from the first record after the last record in the previous query. To ensure API performance, you can use this parameter together with **marker** to turn pages. For example, if there are 50 records on each page, you can directly specify **offset** to jump to the specified page within page 1 and 11. If you want to view records displayed on pages 12 to 22, you need to use the **marker** value returned on page 11 as the **marker** value for the next query.
    **Value**: The value is an integer ranging from 0 to 500. The default value is **0**.
  --security_type
    optional    string    query    **Parameter description**: name of the security situation awareness configuration item.
  --target_id
    optional    string    query    **Parameter description**: ID of the resource to be bound. This parameter must be used together with **target_type**. If **target_type** is set to **PRODUCT**, the format of **target_id** is *Resource space ID*:*Product ID*.
  --target_type
    optional    string    query    **Parameter description**: type of the resource to be bound. Currently, only products are supported.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IoTDA ListSecurityProfiles --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IoTDA ListSecurityProfiles --skeleton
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
    "security_type": "value",
    "target_id": "value",
    "target_type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud IoTDA ListSecurityProfiles --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  security_profiles.[N].profile_id
    string    Security situation awareness configuration ID.
  security_profiles.[N].security_type
    string    Security situation awareness configuration type.
  security_profiles.[N].alarm_level
    string    Severity of a security situation awareness alarm. Options: **CRITICAL**, **MAJOR**, and **MINOR**.
  security_profiles.[N].security_level
    string    Security risk level of the security situation awareness item. Options: **BASIC_SECURITY** (basic), **ADVANCE_SECURITY** (advanced), and **ULTIMATE_SECURITY** (ultimate).
  security_profiles.[N].enable
    boolean    Whether security situation awareness is enabled.
  security_profiles.[N].profile.[N].key
    string    Name of the security situation awareness item.
  security_profiles.[N].profile.[N].value
    object    Configuration value of the security situation awareness item. For details about the data format, see the description of the API for creating security situation awareness.
  security_profiles.[N].profile_targets.target_type
    string    Object bound to the security situation awareness configuration. Currently, only the product level is supported, and only the device-level security situation awareness items take effect.
  security_profiles.[N].profile_targets.target_ids.[N]
    array<string>    List of bound object IDs. When **target_type** is set to **PRODUCT**, the product ID can be duplicate in different resource spaces. The value of **target_id** is in the format of *Resource space ID*:*Product ID*. The resource space ID and product ID are combined using a colon (:).
  page.count
    integer    Total number of records that meet the query conditions.
  page.marker
    string    ID of the last record in this query, which can be used in the next query.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "page": {
    "count": 10,
    "marker": "5c90fa7d3c4e4405e8525079"
  },
  "security_profiles": [
    {
      "alarm_level": "CRITICAL",
      "enable": true,
      "profile": [
        {
          "key": "memory_threshold",
          "value": 80
        }
      ],
      "profile_id": "04ed32dc1b0025b52fe3c01a27c2babc",
      "profile_targets": {
        "target_ids": [
          "1d7616926636486cb05120018018cafc:67443bd4ad7db3647deb4f7a"
        ],
        "target_type": "PRODUCT"
      },
      "security_level": "BASIC_SECURITY",
      "security_type": "DEVICE_MEMORY_CHECK"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
