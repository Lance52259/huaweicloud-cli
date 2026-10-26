# ReportSystemVersionInfo

This API is used to report system version information.

**Interface SLA:**

|SLA|Definition|
|-----|-----|
|Request success rate| ≥ 99.9%|
|Availability|Tier 1|
|Data consistency|Eventual consistency can be achieved. The duration of inconsistency is less than 1 minute.|
|Throughput|10 TPS|
|TP50 request latency|1000 ms|
|TP99.9 request latency|2000 ms|


- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `PUT /rest/cmdb/v2/system-infos`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --system_infos.[N].alias
    required    string    body    Network element name.
  --system_infos.[N].ipaddress
    required    string    body    IP address.
  --system_infos.[N].name
    required    string    body    Network element unique identifier.
  --system_infos.[N].product_name
    required    string    body    Product name.
  --system_infos.[N].product_version
    required    string    body    Product version.
  --system_infos.[N].product_patch_version.[N]
    optional    array<string>    body    Patch version.
  --system_infos.[N].sub_system_infos.[N].alias
    optional    string    body    Sub Network element name.
  --system_infos.[N].sub_system_infos.[N].ipaddress
    optional    string    body    Sub Network IP address.
  --system_infos.[N].sub_system_infos.[N].name
    optional    string    body    Sub Network element unique identifier.
  --system_infos.[N].sub_system_infos.[N].product_name
    optional    string    body    Sub product name.
  --system_infos.[N].sub_system_infos.[N].product_patch_version.[N]
    optional    array<string>    body    Sub patch version.
  --system_infos.[N].sub_system_infos.[N].product_version
    optional    string    body    Sub product version.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneOCHCS ReportSystemVersionInfo --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneOCHCS ReportSystemVersionInfo --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "system_infos": [
      {
        "alias": "value",
        "ipaddress": "value",
        "name": "value",
        "product_name": "value",
        "product_patch_version": [
          {}
        ],
        "product_version": "value",
        "sub_system_infos": [
          {
            "alias": "value",
            "ipaddress": "value",
            "name": "value",
            "product_name": "value",
            "product_patch_version": [
              {}
            ],
            "product_version": "value"
          }
        ]
      }
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneOCHCS ReportSystemVersionInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  resultCode
    string    result code.
  resultData
    string    result data.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "resultCode": "string",
  "resultData": "string"
}
```

## Common Error Codes

No built-in error code data for this service.
