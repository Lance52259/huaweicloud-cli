# ListTags

This API is used to query image tags using search criteria and display them in a list.

- Service: IMS (IMS)
- API Version: v2
- Request: `GET /v1/cloudimages/tags`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --__imagetype
    optional    string    query    Specifies the image type. The following types are supported:
    Public image: The value is gold.
    Private image: The value is private.
    Shared image: The value is shared.
  --__os_type
    optional    string    query    Specifies the image OS type. Available values include:Linux, Windows, Other
  --__platform
    optional    string    query    Specifies the image platform type. The value can be Windows, Ubuntu, RedHat, SUSE, CentOS, Debian, OpenSUSE, Oracle Linux, Fedora, Other, CoreOS, or EulerOS.
  --architecture
    optional    string    query    Specifies the image architecture type. The value can be:
    x86
    arm
  --created_at
    optional    string    query    Specifies the time when the image was created. Images can be queried by time. The value is in the format of Operator:UTC time.
    The following operators are supported:
    gt: greater than
    gte: greater than or equal to
    lt: less than
    lte: less than or equal to
    eq: equal to
    neq: not equal to
    The time format is yyyy-MM-ddThh:mm:ssZ or yyyy-MM-dd hh:mm:ss.
    For example, to query images created before Oct 28, 2018 10:00:00, set the value of created_at as follows:
    created_at=lt:2018-10-28T10:00:00Z
  --enterprise_project_id
    optional    string    query    Specifies the enterprise project to which the images to be queried belong.
  --id
    optional    string    query    Specifies the image ID.
  --limit
    optional    integer    query    Specifies the number of images to be queried. The value is an integer and is 500 by default.
  --member_status
    optional    string    query    Specifies the member status. The value can be accepted, rejected, or pending. accepted: indicates that the shared image is accepted. rejected indicates that the image shared by others is rejected. pending indicates that the image shared by others needs to be confirmed. To use this parameter, set visibility to shared during the query.
  --min_disk
    optional    integer    query    Specifies the minimum disk space (GB) required for running the image. The value ranges from 40 GB to 255 GB.
  --name
    optional    string    query    Specifies the image name.
  --page
    optional    integer    query    Page number, indicating which page of data needs to be queried. The default value is 1.
  --status
    optional    string    query    Specifies the image status. The value can be one of the following:
    queued: indicates that the image metadata has already been created, and it is ready for the image file to upload.
    saving: indicates that the image file is being uploaded to the backend storage.
    deleted: indicates that the image has been deleted.
    killed: indicates that an error occurs on the image uploading.
    active: indicates that the image is available for use.
  --updated_at
    optional    string    query    Specifies the time when the image was modified. Images can be queried by time. The value is in the format of Operator:UTC time.
    The following operators are supported:
    gt: greater than
    gte: greater than or equal to
    lt: less than
    lte: less than or equal to
    eq: equal to
    neq: not equal to
    The time format is yyyy-MM-ddThh:mm:ssZ or yyyy-MM-dd hh:mm:ss.
    For example, to query images updated before Oct 28, 2018 10:00:00, set the value of updated_at as follows:
    updated_at=lt:2018-10-28T10:00:00Z
  --virtual_env_type
    optional    string    query    Specifies the environment where the image is used. The value can be FusionCompute, Ironic, DataImage, or IsoImage.
    For an ECS image (system disk image), the value is FusionCompute.
    For a data disk image, the value is DataImage.
    For a BMS image, the value is Ironic.
    For an ISO image, the value is IsoImage.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IMS ListTags --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IMS ListTags --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "__imagetype": "value",
    "__os_type": "value",
    "__platform": "value",
    "architecture": "value",
    "created_at": "value",
    "enterprise_project_id": "value",
    "id": "value",
    "limit": 1,
    "member_status": "value",
    "min_disk": 1,
    "name": "value",
    "page": 1,
    "status": "value",
    "updated_at": "value",
    "virtual_env_type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud IMS ListTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  tags.[N]
    array<string>    Lists the tags.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "tags": [
    "jjjj.11111",
    "uuuu.22222",
    "234.4",
    "test",
    "image"
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
