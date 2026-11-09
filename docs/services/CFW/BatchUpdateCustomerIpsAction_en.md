# BatchUpdateCustomerIpsAction

This API is used to update the actions of custom IPS rules in batches.

- Service: CFW (CFW)
- API Version: v1
- Request: `POST /v1/{{project_id}}/ips/custom-rule/action`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --fw_instance_id
    required    string    body    **Definition**
    Firewall ID. It is a unique ID generated after a firewall instance is created. You can obtain the firewall ID by referring to [Obtaining a Firewall ID](cfw_02_0028.xml).
    **Constraints**
    N/A
    **Range**
    32-bit UUID.
    **Default Value**
    N/A
  --ips_ids.[N]
    required    array<string>    body    **Definition**
    IPS rule ID, which can be obtained by calling the API for obtaining the IPS rule list. The ID is the value of **data.records.ips_id**.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --action_type
    optional    integer    body    **Definition**
    Action of a custom IPS rule. This parameter is required only if a custom IPS rule is updated.
    **Constraints**
      N/A
    **Range**
    **0**: Only logs are recorded.
    **1**: Reset/Block
    **Default Value**
      N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CFW BatchUpdateCustomerIpsAction --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CFW BatchUpdateCustomerIpsAction --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "action_type": 0,
    "fw_instance_id": "string",
    "ips_ids": [
      {}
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
hcloud CFW BatchUpdateCustomerIpsAction --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data.id
    string    **Definition**
    Firewall ID.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "id": "bc11e773-35cc-478c-a91c-772ed077e06e"
  }
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "CFW.00200003",
  "error_msg": "Parameter error."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
