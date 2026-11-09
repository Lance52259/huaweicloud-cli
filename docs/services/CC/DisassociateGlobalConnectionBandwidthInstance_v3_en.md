# DisassociateGlobalConnectionBandwidthInstance

This API is used to unbind a global connection bandwidth from an instance.

- Service: CC (CC)
- API Version: v3
- Request: `POST /v3/{{domain_id}}/gcb/gcbandwidths/{{id}}/disassociate-instance`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_id
    required    string    path    Account ID.
  --id
    required    string    path    Instance ID.
  --gcbandwidths.[N]
    required    array<string>    body    Detailed information about the instance that the global connection bandwidth is unbound from.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CC DisassociateGlobalConnectionBandwidthInstance/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CC DisassociateGlobalConnectionBandwidthInstance/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "gcbandwidths": [
      {}
    ]
  },
  "path": {
    "domain_id": "f87a4b574ba18fbc43fcbdccdcdf48944caa",
    "id": "ec3d671a-8427-4472-b57a-865079af7159"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CC DisassociateGlobalConnectionBandwidthInstance/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    Request ID.
  gcbandwidths.[N]
    array<string>    Response to the operation for unbinding a global connection bandwidth from an instance.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "gcbandwidths": [
    {
      "message": "",
      "project_id": "XXX",
      "region_id": "global",
      "resource_id": "37289f8a-8fd2-4eff-a6c4-f3b94bdbb1bc",
      "resource_type": "GEIP",
      "result": "success"
    }
  ],
  "request_id": "1b90e4762e3090961a30ca3a712dc0ed"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
