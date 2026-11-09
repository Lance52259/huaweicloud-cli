# BatchModifyBandwidth

This API is not applicable to batch bandwidth update, shared bandwidth update, and yearly/monthly bandwidth update.

- Service: EIP (EIP)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/batch-bandwidths/modify`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --bandwidths.[N].id
    required    string    body    - Function description: unique identifier of the bandwidth
  --bandwidths.[N].charge_mode
    optional    string    body    Whether the bandwidth is billed by traffic, bandwidth, or 95th percentile bandwidth (enhanced).
     The value can be bandwidth, traffic, or 95peak_plus (billed by enhanced 95th percentile bandwidth). If the value is an empty character string or no value is specified, the value bandwidth is used.
     Only shared bandwidths support 95peak_plus (enhanced 95th percentile bandwidth). If you choose to be billed by 95th percentile bandwidth (enhanced), you need to specify the guaranteed bandwidth percentage. The default value is 20%.
  --bandwidths.[N].name
    optional    string    body    The value is a string of 1 to 64 characters, including digits, letters, underscores (_), and hyphens (-).
     Bandwidth name
     Either name or size must be specified.
  --bandwidths.[N].size
    optional    integer    body    The value ranges from 1 Mbit/s to 2000 Mbit/s by default. (The specific range may vary by region. You can see the available bandwidth range on the management console.) If the parameter is not included, the bandwidth size will not be changed.
     Bandwidth size in Mbit/s
     Either name or size must be specified.
     If a decimal fraction (for example 10.2) or a character string (for example "10") is specified, the specified value will be automatically converted to an integer.
     Either name or size must be specified.
     The minimum increment for bandwidth adjustment varies depending on the bandwidth range. The details are as follows:
     The minimum increment is 1 Mbit/s if the allowed bandwidth ranges from 0 Mbit/s to 300 Mbit/s (with 300 Mbit/s included).
     The minimum increment is 50 Mbit/s if the allowed bandwidth ranges from 300 Mbit/s to 1,000 Mbit/s.
     The minimum increment is 500 Mbit/s if the allowed bandwidth is greater than 1,000 Mbit/s.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud EIP BatchModifyBandwidth/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud EIP BatchModifyBandwidth/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "bandwidths": [
      {
        "charge_mode": "bandwidth",
        "id": "string",
        "name": "string",
        "size": 0
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud EIP BatchModifyBandwidth/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  success_resources.[N].id
    string    - Function Description: Indicates the ID of the bandwidth that is successfully updated.
  failure_resources.[N].id
    string    - Function Description: Indicates the ID of the bandwidth that fails to be updated.
  failure_resources.[N].code
    string    - Function Description: Error Code
  failure_resources.[N].message
    string    - Function Description: Error Message
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "failure_resources": [
    {
      "code": "VPC.0319",
      "id": "f2549bed-c419-4f58-9609-7ade104772bb",
      "message": "updateBandwidth bandwidth failed. the bandwidth is share bandwidth."
    }
  ],
  "success_resources": [
    {
      "id": "837d84a0-b940-4401-9477-4a99de1979a7"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
