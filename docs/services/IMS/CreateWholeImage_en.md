# CreateWholeImage

This API is used to create a full-ECS image from an ECS, Cloud Server Backup Service (CSBS) backup, or Cloud Backup and Recovery (CBR) backup. The API is an asynchronous one. If it is successfully called, the cloud system receives the request to create a full-ECS image. However, you need to use the asynchronous job query API to query the image creation status. For details, see Asynchronous Job Query.

- Service: IMS (IMS)
- API Version: v2
- Request: `POST /v1/cloudimages/wholeimages/action`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --name
    required    string    body    Specifies the image name. For detailed description, see Image Attributes.
  --backup_id
    optional    string    body    Specifies the CSBS backup ID or CBR backup ID.
    To obtain the CSBS backup ID, perform the following operations:
    Log in to the management console.
    Under Storage, click Cloud Server Backup Service.
    In the backup list, expand details of the backup to obtain its ID.
  --description
    optional    string    body    Provides supplementary information about the image. For detailed description, see Image Attributes.
  --enterprise_project_id
    optional    string    body    Specifies the enterprise project that the image belongs to.
    If the value is 0 or left blank, the image belongs to the default enterprise project.
    If the value is a UUID, the image belongs to the enterprise project corresponding to the UUID.
    For more information about enterprise projects and how to obtain enterprise project IDs, see Enterprise Center.
  --image_tags.[N].key
    optional    string    body    Specifies the tag key.
  --image_tags.[N].value
    optional    string    body    Specifies the tag value.
  --instance_id
    optional    string    body    Specifies the ECS ID. This parameter is required when an ECS is used to create a full-ECS image.
    To obtain the ECS ID, perform the following operations:
    Log in to management console.
    Under Computing, click Elastic Cloud Server.
    In the ECS list, click the name of the ECS and view its ID.
  --max_ram
    optional    integer    body    Specifies the maximum memory of the image in the unit of MB. This parameter is not configured by default.
  --min_ram
    optional    integer    body    Specifies the minimum memory of the image in the unit of MB. The default value is 0, indicating that the memory is not restricted.
  --tags.[N]
    optional    array<string>    body    Lists the image tags. The value is left blank by default.Use either tags or image_tags.
  --vault_id
    optional    string    body    Specifies the ID of the vault to which an ECS is to be added or has been added.
    To create a full-ECS image from an ECS, create a backup from the ECS and then use the backup to create a full-ECS image. If a CBR backup is created, vault_id is mandatory. If a CSBS backup is created, vault_id is optional.
  --whole_image_type
    optional    string    body    Specifies the method of creating a full-ECS image.
    If a CBR backup is used to create a full-ECS image, this parameter is mandatory and the value must be CBR. In this case, backup_id is the CBR backup ID.
    If a CSBS backup is used to create a full-ECS image, this parameter can be left blank and the default value CSBS will be used. In this case, backup_id is the CSBS backup ID.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IMS CreateWholeImage --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IMS CreateWholeImage --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "backup_id": "string",
    "description": "string",
    "enterprise_project_id": "string",
    "image_tags": [
      {
        "key": "key1",
        "value": "value"
      }
    ],
    "instance_id": "string",
    "max_ram": 0,
    "min_ram": 0,
    "name": "instance_whole_image",
    "tags": [
      {}
    ],
    "vault_id": "string",
    "whole_image_type": "string"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud IMS CreateWholeImage --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    Specifies the asynchronous job ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "4010a32b5f909853015f90aaa24b0015"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
