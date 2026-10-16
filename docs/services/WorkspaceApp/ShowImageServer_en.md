# ShowImageServer

Queries whether the data of this API in the specified image instance is the same as that queried by **list**.

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `GET /v1/{{project_id}}/image-servers/{{server_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --server_id
    required    string    path    Unique ID of the image instance.
```

## Examples

```bash
hcloud WorkspaceApp ShowImageServer --cli-profile=profileName --project_id=value --server_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Unique instance ID.
  name
    string    Image instance name.
  description
    string    Description.
  image_ref.id
    string    Unique ID of the image source.
  image_ref.image_type
    string    Image source type. Options:
    **gold**: KooGallery image
    **public**: public image
    **private**: private image
    **shared**: shared image
    **other**: other images
  image_ref.spce_code
    string    Specification code of the image source. This parameter is mandatory when the value of image type is set to **gold**.
  image_ref.product_id
    string    Product ID of the image source. This parameter is mandatory when the value of image type is set to **gold**.
  server_group_id
    string    APS server group ID.
  app_group_id
    string    Application group ID.
  server_id
    string    APS instance ID.
  instance_id
    string    ECS ID.
  image_id
    string    Unique ID of an image product.
  status
    string    Image instance status:
    * **CREATING**: The instance is being created.
    * **ACTIVE**: The instance is running properly.
    * **BUILDING**: The image is being created.
    * **BUILT**: The image task is complete.
    * **ERROR**: The instance is abnormal.
    * **DELETING**: The instance is being deleted.
    * **NULL**: not set
  authorize_accounts.[N].account
    string    User (group).
  authorize_accounts.[N].account_type
    string    User type.
    **USER**: user
    **USER_GROUP**: user group.
  authorize_accounts.[N].domain
    string    Domain name.
  create_time
    string    Time when an image instance is created.
  update_time
    string    Update time.
  enterprise_project_id
    string    Enterprise project ID. This parameter is required only for enterprise projects. (If this parameter is left empty or set to **0**, the default enterprise project is used.)
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "app_group_id": "xxx-xxx-xxx-xx",
  "authorize_accounts": [
    {
      "account": "zhangsan***@test.com",
      "account_type": "USER_GROUP",
      "domain": "siv.***.huawei.com"
    }
  ],
  "create_time": "2022-03-07T10:40:43.858Z",
  "description": "Test image instance.",
  "enterprise_project_id": "xxx-xxx-xx-x-x-xx",
  "id": "222xx-xxxsdfsadf-xxx",
  "image_id": "xxx-xxx-xxx-xx",
  "image_ref": {
    "id": "1",
    "image_type": "private",
    "product_id": "00301-1238008-0--0",
    "spce_code": "78b3e72878a81a9b3bfd2b3c912c0f58"
  },
  "instance_id": "cc5279d6-xxxx-xx-xxx-b87a97cf02af",
  "name": "Test image instance",
  "server_group_id": "xxx-xxx-xxx-xx",
  "server_id": "xxx-xxx-xxx-xx",
  "status": "BUILDING",
  "update_time": "2022-03-07T10:40:43.858Z"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
