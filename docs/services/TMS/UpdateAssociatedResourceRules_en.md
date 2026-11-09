# UpdateAssociatedResourceRules

Batch update rules. The updated information on the rules will overwrite the original content.

- Service: TMS (TMS)
- API Version: v1
- Request: `PUT /v2/tms/associated-resources/rules/batch-update`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --rules.[N].auto_delete_status
    optional    string    body    The capability status is automatically deleted after the relationship is deleted. The value can be enable or disable.
  --rules.[N].existing_resource_status
    optional    string    body    Effective status of existing resources: enable, disable.
  --rules.[N].region_id
    optional    string    body    rule region ID
  --rules.[N].setting_name
    optional    string    body    rule setting name
  --rules.[N].tag_keys.[N]
    optional    array<string>    body    List of tag keys
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud TMS UpdateAssociatedResourceRules --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud TMS UpdateAssociatedResourceRules --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "rules": [
      {
        "auto_delete_status": "string",
        "existing_resource_status": "string",
        "region_id": "string",
        "setting_name": "string",
        "tag_keys": [
          {}
        ]
      }
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud TMS UpdateAssociatedResourceRules --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  rules.[N].setting_name
    string    Rule setting name
  rules.[N].tag_keys.[N]
    array<string>    The rule specifies the scope of labels. If it is empty, it indicates that the rule applies to all labels.
  rules.[N].existing_resource_status
    string    Feature switch, indicating whether the rule takes effect for existing resources.
  rules.[N].auto_delete_status
    string    Feature switch, which determines whether to automatically delete the tags that are the same as the tag key of the primary resource from the sub-resource after the relationship between the primary resource and the sub-resource is deleted.
  rules.[N].status
    string    rule status
  rules.[N].region_id
    string    reule region ID
  errors.[N].error_code
    string    error code
  errors.[N].error_msg
    string    error message
  errors.[N].setting_name
    string    Rule setting name
  errors.[N].region_id
    string    region ID
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "errors": [
    {
      "error_code": "TMS.0002",
      "error_msg": "Maximum 100 keys allowed.",
      "region_id": "cn-north-7",
      "setting_name": "rule:AssociatePublicip-DisassociatePublicip-TagServer:Ecs-Cloudservers:Vpc-Publicips"
    }
  ],
  "rules": [
    {
      "auto_delete_status": "enabled",
      "existing_resource_status": "enabled",
      "region_id": "cn-north-7",
      "setting_name": "rule:AttachVolume-DetachVolume-TagServer:Ecs-Cloudservers:Evs-Volumes",
      "status": "enabled",
      "tag_keys": [
        "key1",
        "key2"
      ]
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
