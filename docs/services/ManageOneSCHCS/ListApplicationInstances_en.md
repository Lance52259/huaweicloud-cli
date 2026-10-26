# ListApplicationInstances

Query application List V2.0.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/application/v5.0/applications`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --app_ids
    optional    string    query    Indicates the app ids.
  --architecture
    optional    string    query    Application platform
  --architecture_version
    optional    string    query    Application platform version(length is from 0 to 32).
  --can_operate
    optional    string    query    Whether the operation can be performed
  --display_name
    optional    string    query    Indicates the application department(length is from 1 to 64).
  --enterprise_project_id
    optional    string    query    Home Enterprise Project(length is 36).
  --environment_group_id
    optional    string    query    Environment group ID.(length is from 0 to 36).
  --incharger
    optional    string    query    Indicates the incharger(length is from 0 to 64).
  --page_no
    optional    string    query    Indicates the start position for pagination query. The default value is 1.
  --page_size
    optional    string    query    Indicates the maximum number of data records displayed on each page during a pagination query. The value ranges from 1 to 100. The default value is 10.
  --sort_key
    optional    string    query    Indicates the sort key(name supported,By creation time by default).
  --sort_order
    optional    string    query    Indicates the sort order(asc or desc).
  --status
    optional    string    query    Indicates the status of the application. The value can contain 1 to 36 characters.
  --type_id
    optional    string    query    Indicates the application type id(length is 32).
  --vdc_id
    optional    string    query    Indicates the vdc id(length is 36).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS ListApplicationInstances --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ListApplicationInstances --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "app_ids": "value",
    "architecture": "value",
    "architecture_version": "value",
    "can_operate": "value",
    "display_name": "value",
    "enterprise_project_id": "value",
    "environment_group_id": "value",
    "incharger": "value",
    "page_no": "value",
    "page_size": "value",
    "sort_key": "value",
    "sort_order": "value",
    "status": "value",
    "type_id": "value",
    "vdc_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS ListApplicationInstances --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "application": [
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
  ],
  "total": 1
}
```

## Common Error Codes

No built-in error code data for this service.
