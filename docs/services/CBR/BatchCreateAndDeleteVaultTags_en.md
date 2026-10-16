# BatchCreateAndDeleteVaultTags

This API is used to add or delete tags for a specified resource in batches.

 TMS uses this API to manage service resource tags.

 A resource can have a maximum of 10 tags.

 This API is idempotent.
 If there are duplicate keys in the request body when you add tags, an error is reported.
 If a to-be-created tag has the same key as an existing tag, the tag will be created and overwrite the existing one.
 When deleting tags, you can upload duplicate keys.
 When deleting tags, if some tags do not exist, the operation is considered to be successful by default. The character set of the tags will not be checked. A key and a value can respectively consist of up to 127 and 255 characters. When you delete tags, the tag structure cannot be missing, and the key cannot be left blank or be an empty string.


- Service: CBR (CBR)
- API Version: v1
- Request: `POST /v3/{{project_id}}/vault/{{vault_id}}/tags/action`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --vault_id
    required    string    path    Resource ID
  --action
    required    string    body    Operation to be performed. The value can be set to **create** or **delete** only.
  --sys_tags.[N].key
    optional    string    body    Key.
    Key of the system tag, which is obtained from the whitelist and cannot be defined randomly.
    Currently, only the **_sys_enterprise_project_id** field is supported, and the corresponding **value** indicates the enterprise project ID.
  --sys_tags.[N].value
    optional    string    body    Value Currently, only the enterprise project ID is used. The default enterprise project ID is **0**.
  --tags.[N].key
    optional    string    body    Tag key. A key consists of up to 36 characters. A key cannot be an empty string. Spaces before and after a key will be discarded. A key cannot contain the following characters: ASCII (0-31), equal signs (=), asterisks (*), left angle brackets (<), right angle brackets (>), backslashes (\), commas (,), vertical bars (|), and slashes (/). 
    [A key can contain only letters, digits, hyphens (-), and underscores (_).](tag:hws,hws_hk,fcs_vm,ctc) 
    [A key can contain only letters, digits, underscores (_), and hyphens (-).](tag:dt,ocb,tlf,sbc,g42,hcso_dt,tm)
  --tags.[N].value
    optional    string    body    Tag value. A value is mandatory when a tag is added and optional when a tag is deleted. A value consists of up to 43 characters. A value can be an empty string. Spaces before and after a value will be discarded. A value cannot contain the following characters: ASCII (0-31), equal signs (=), asterisks (*), left angle brackets (<), right angle brackets (>), backslashes (\), commas (,), vertical bars (|), and slashes (/). 
    [A value can contain only letters, digits, hyphens (-), underscores (_), and periods (.).](tag:hws,hws_hk,fcs_vm,ctc) 
    [A value can contain only letters, digits, underscores (_), and hyphens (-).](tag:dt,ocb,tlf,sbc,g42,hcso_dt,tm)
```

## Examples

1. Run `hcloud CBR BatchCreateAndDeleteVaultTags --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CBR BatchCreateAndDeleteVaultTags --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "action": "value",
    "sys_tags": [
      {
        "key": "value",
        "value": "value"
      }
    ],
    "tags": [
      {
        "key": "value",
        "value": "value"
      }
    ]
  },
  "path": {
    "project_id": "value",
    "vault_id": "value"
  }
}
```

```bash
hcloud CBR BatchCreateAndDeleteVaultTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
