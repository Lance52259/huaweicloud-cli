# ListImageServers

Queries image instances.

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `GET /v1/{{project_id}}/image-servers`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --enterprise_project_id
    optional    string    query    Enterprise project ID. (If this parameter is left blank or set to **0**, the default enterprise project is used.)
  --limit
    optional    integer    query    Number of records to be queried. The value ranges from 1 to 100. The default value is **10**.
  --offset
    optional    integer    query    Query offset. The default value is **0**.
  --server_id
    optional    string    query    Unique ID of the image instance.
  --server_name
    optional    string    query    Image instance name, which supports partial match.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WorkspaceApp ListImageServers --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WorkspaceApp ListImageServers --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "limit": 1,
    "offset": 1,
    "server_id": "value",
    "server_name": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud WorkspaceApp ListImageServers --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Total
  items.[N].id
    string    Unique instance ID.
  items.[N].name
    string    Image instance name.
  items.[N].description
    string    Description.
  items.[N].image_ref.id
    string    Unique ID of the image source.
  items.[N].image_ref.image_type
    string    Image source type. Options:
    **gold**: KooGallery image
    **public**: public image
    **private**: private image
    **shared**: shared image
    **other**: other images
  items.[N].image_ref.spce_code
    string    Specification code of the image source. This parameter is mandatory when the value of image type is set to **gold**.
  items.[N].image_ref.product_id
    string    Product ID of the image source. This parameter is mandatory when the value of image type is set to **gold**.
  items.[N].server_group_id
    string    APS server group ID.
  items.[N].app_group_id
    string    Application group ID.
  items.[N].server_id
    string    APS instance ID.
  items.[N].instance_id
    string    ECS ID.
  items.[N].image_id
    string    Unique ID of an image product.
  items.[N].status
    string    Image instance status:
    * **CREATING**: The instance is being created.
    * **ACTIVE**: The instance is running properly.
    * **BUILDING**: The image is being created.
    * **BUILT**: The image task is complete.
    * **ERROR**: The instance is abnormal.
    * **DELETING**: The instance is being deleted.
    * **NULL**: not set
  items.[N].authorize_accounts.[N].account
    string    User (group).
  items.[N].authorize_accounts.[N].account_type
    string    User type.
    **USER**: user
    **USER_GROUP**: user group.
  items.[N].authorize_accounts.[N].domain
    string    Domain name.
  items.[N].create_time
    string    Time when an image instance is created.
  items.[N].update_time
    string    Update time.
  items.[N].enterprise_project_id
    string    Enterprise project ID. This parameter is required only for enterprise projects. (If this parameter is left empty or set to **0**, the default enterprise project is used.)
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 2,
  "items": [
    {
      "app_group_id": "",
      "authorize_accounts": [
        {
          "account": "user0012",
          "account_type": "USER"
        }
      ],
      "create_time": "2024-05-07T07:54:21.009Z",
      "description": "A test of creating an image instance.",
      "enterprise_project_id": "0",
      "id": "697612196993040384",
      "image_id": "",
      "image_ref": {
        "id": "da02e5ca-c6ec-4685-8ecb-f116bb5bdd2c",
        "image_type": "gold",
        "product_id": "",
        "spce_code": "90a6e84bb3e822fe54999b6be5bbae1e"
      },
      "instance_id": "",
      "name": "test_instance_1",
      "server_group_id": "dae99966-76c4-4995-adaf-e8e2ab36869a",
      "server_id": "",
      "status": "CREATING",
      "update_time": "2024-05-07T07:54:22.329Z"
    },
    {
      "app_group_id": "627991243116249088",
      "authorize_accounts": [
        {
          "account": "user001",
          "account_type": "USER"
        }
      ],
      "create_time": "2023-10-28T04:58:34.058Z",
      "description": "",
      "enterprise_project_id": "0",
      "id": "627989489700044800",
      "image_id": "",
      "image_ref": {
        "id": "da02e5ca-c6ec-4685-8ecb-f116bb5bdd2c",
        "image_type": "gold",
        "product_id": "",
        "spce_code": "90a6e84bb3e822fe54999b6be5bbae1e"
      },
      "instance_id": "989e6391-43b5-49a7-a684-6c36e7ad714a",
      "name": "test_instance_2",
      "server_group_id": "898dda82-4d61-4c3d-bff2-679e61cd34f3",
      "server_id": "wksapp-08722b58-6900-4c03-bfc0-99e1a056b8ad",
      "status": "ACTIVE",
      "update_time": "2023-10-28T05:05:33.826Z"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
