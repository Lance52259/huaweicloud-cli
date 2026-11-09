# UpdateServerName

This API is used to modify the information of a source server in SMS to facilitate server management.

- Service: SMS (SMS)
- API Version: v3
- Request: `PUT /v3/sources/{{source_id}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --source_id
    required    string    path    The ID of the source server in SMS.
  --disks.[N].adjust_size
    optional    integer    body    The new size.
  --disks.[N].id
    optional    string    body    The disk ID.
  --disks.[N].need_migration
    optional    boolean    body    The disk name.
  --disks.[N].physical_volumes.[N].adjust_size
    optional    integer    body    The new size.
  --disks.[N].physical_volumes.[N].id
    optional    string    body    The database record ID.
  --disks.[N].physical_volumes.[N].need_migration
    optional    boolean    body    Indicates whether it needs to be migrated.
  --migprojectid
    optional    string    body    The ID of the migration project to which the source server belongs after the modification.
  --name
    optional    string    body    The new name of the source server.
  --volume_groups.[N].adjust_size
    optional    integer    body    The new size.
  --volume_groups.[N].id
    optional    string    body    The volume group ID.
  --volume_groups.[N].logical_volumes.[N].adjust_size
    optional    integer    body    The new size.
  --volume_groups.[N].logical_volumes.[N].id
    optional    string    body    The logical volume ID.
  --volume_groups.[N].logical_volumes.[N].need_migration
    optional    boolean    body    Indicates whether it needs to be migrated.
  --volume_groups.[N].need_migration
    optional    boolean    body    Indicates whether it needs to be migrated.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SMS UpdateServerName --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SMS UpdateServerName --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "disks": [
      {
        "adjust_size": 0,
        "id": "string",
        "need_migration": true,
        "physical_volumes": [
          {
            "adjust_size": 0,
            "id": "string",
            "need_migration": true
          }
        ]
      }
    ],
    "migprojectid": "string",
    "name": "string",
    "volume_groups": [
      {
        "adjust_size": 0,
        "id": "string",
        "logical_volumes": [
          {
            "adjust_size": 0,
            "id": "string",
            "need_migration": true
          }
        ],
        "need_migration": true
      }
    ]
  },
  "path": {
    "source_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SMS UpdateServerName --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  
    string    The information about the source server with a specified ID was modified successfully.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{}
```
### Error response example (HTTP 403)

```json
{
  "details": [
    {
      "error_code": "SMS.9004",
      "error_msg": "You do not have permission to perform action XXX on resource XXX."
    }
  ],
  "encoded_authorization_message": "XXXXXX",
  "error_code": "SMS.9004",
  "error_msg": "The current account does not have the permission to execute policy. You do not have permission to perform action XXX on resource XXX.",
  "error_param": [
    "You do not have permission to perform action XXX on resource XXX."
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
