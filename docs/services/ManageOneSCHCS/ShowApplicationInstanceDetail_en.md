# ShowApplicationInstanceDetail

Query application detail V2.0.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/application/v5.0/applications/{{id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --id
    required    string    path    Indicates the app id.
```

## Examples

```bash
hcloud ManageOneSCHCS ShowApplicationInstanceDetail --cli-profile=profileName --id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "additional_attributes": [
    {
      "description": "qweqwe",
      "name": "qweqwe"
    }
  ],
  "app_member": [
    {
      "description": "A maximum of three owners and three implementers are allowed.",
      "email": "Email",
      "name": "Name",
      "order_by": "Sequence",
      "phone": "Phone",
      "type": "type, owner-INCHARGER, implementer-SUPPORTER"
    }
  ],
  "architecture": "application platform (a string of 1 to 32 characters)",
  "architecture_version": "Application Platform Version",
  "attachments": [
    {
      "file_size": 32444,
      "id": "04eb1aa1-2e00-44d2-b280-eab68c18b574",
      "name": "222222222222222.PNG"
    }
  ],
  "createTime": "1700208931000",
  "creator": "280851f6fb994d7bbfeda0934b4d32eb",
  "creator_name": null,
  "description": "application description (a string of 0 to 256 characters)",
  "display_name": "display name (a string of 1 to 64 characters)",
  "domain_id": "Domain ID",
  "enterprise_project": {
    "id": "aa9f63cf3238482da2c070fcfd752a73",
    "name": "xxxxxxxx"
  },
  "environment_group": {
    "id": "aa9f63cf3238482da2c070fcfd752a73",
    "name": "xxxxxxxx"
  },
  "id": "5877E6A7E7B73029950B72CF6E4620E6",
  "isApproveAdm": true,
  "isCancel": true,
  "modifyTime": null,
  "name": "application ID (a string of 1 to 64 characters)",
  "projects": [
    {
      "id": "aa9f63cf3238482da2c070fcfd752a73",
      "name": "cn-global-137_p1"
    }
  ],
  "sourceSystem": "SCApp",
  "status": "running",
  "tags": [
    {
      "key": "key",
      "value": "key value--A maximum of 10 groups of keys and values are supported."
    }
  ],
  "type": {
    "id": "6F0DD87E8B52347786D229EB1D1F1243",
    "name": "eerer"
  },
  "vdc": {
    "id": "9018fee7-bdb0-488f-8572-281bad5abfeb",
    "name": "xxxxxx"
  },
  "version": "application version (a string of 0 to 64 characters)"
}
```

## Common Error Codes

No built-in error code data for this service.
