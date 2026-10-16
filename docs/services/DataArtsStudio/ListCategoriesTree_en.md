# ListCategoriesTree

get categories tree from one workspace

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `GET /v2/{{project_id}}/datamap/categories/workspace/{{workspace_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance
    required    string    header    Instance Id
  --workspace_id
    required    string    path    Workspace Id
```

## Examples

```bash
hcloud DataArtsStudio ListCategoriesTree --cli-profile=profileName --project_id=value --instance=value --workspace_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  categories.[N].guid
    string    guid
  categories.[N].name
    string    name
  categories.[N].description
    string    description
  categories.[N].code
    string    code
  categories.[N].path
    string    path
  categories.[N].alias
    string    alias
  categories.[N].level
    string    level
  categories.[N].ordinal
    integer    ordinal
  categories.[N].name_eng
    string    name_eng
  categories.[N].qualified_name
    string    qualified_name
  categories.[N].create_time
    integer    create_time
  categories.[N].update_time
    integer    update_time
  categories.[N].business_meaning
    string    business_meaning
  categories.[N].parent_guid
    string    parent_guid
  categories.[N].department
    string    department
  categories.[N].data_owner
    string    data_owner
  categories.[N].data_steward
    string    data_steward
  categories.[N].database.[N]
    array<string>    database
  categories.[N].obs_bucket
    string    obs_bucket
  categories.[N].obs_encrypt_bucket
    string    obs_encrypt_bucket
  categories.[N].workspace.[N]
    array<string>    workspace list
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "categories": [
    {
      "alias": "",
      "business_meaning": "",
      "children": [
        {
          "alias": "",
          "business_meaning": "",
          "children": [
            {
              "alias": "",
              "business_meaning": null,
              "children": [],
              "code": "BO000001",
              "create_time": 1740710703609,
              "data_owner": "zt3",
              "data_steward": "",
              "database": null,
              "department": "",
              "description": null,
              "guid": "5392aab49fb3bc57dfa556f9d676a835",
              "level": "L3",
              "name": "zt3",
              "name_eng": "",
              "obs_bucket": null,
              "obs_encrypt_bucket": null,
              "ordinal": 1,
              "parent_guid": null,
              "path": "171abda634d44255961998b067bd2c40/zt1/zt2/BO000001",
              "qualified_name": "zt1.zt2.BO000001@Business.0833a5737480d53b2f25c010dc1a7b88-workspace-171abda634d44255961998b067bd2c40",
              "update_time": 1740710703609,
              "workspace": []
            }
          ],
          "code": "zt2",
          "create_time": 1740710670634,
          "data_owner": "",
          "data_steward": "",
          "database": null,
          "department": "",
          "description": "",
          "guid": "4a20751ad711b17dbd5eb90fccb22e73",
          "level": "L2",
          "name": "zt2",
          "name_eng": "",
          "obs_bucket": null,
          "obs_encrypt_bucket": null,
          "ordinal": 1,
          "parent_guid": null,
          "path": "171abda634d44255961998b067bd2c40/zt1/zt2",
          "qualified_name": "zt1.zt2@Business.0833a5737480d53b2f25c010dc1a7b88-workspace-171abda634d44255961998b067bd2c40",
          "update_time": 1740710670634,
          "workspace": []
        }
      ],
      "code": "zt1",
      "create_time": 1740710623649,
      "data_owner": "",
      "data_steward": "",
      "database": null,
      "department": "",
      "description": "",
      "guid": "b9202c80841f08278b32c590def70e9b",
      "level": "L1",
      "name": "zt1",
      "name_eng": "",
      "obs_bucket": null,
      "obs_encrypt_bucket": null,
      "ordinal": 2,
      "parent_guid": null,
      "path": "171abda634d44255961998b067bd2c40/zt1",
      "qualified_name": "zt1@Business.0833a5737480d53b2f25c010dc1a7b88-workspace-171abda634d44255961998b067bd2c40",
      "update_time": 1740710623649,
      "workspace": []
    },
    {
      "alias": "",
      "business_meaning": "",
      "children": [
        {
          "alias": "",
          "business_meaning": "",
          "children": [
            {
              "alias": "",
              "business_meaning": null,
              "children": [],
              "code": "BO000002",
              "create_time": 1742202731840,
              "data_owner": "azt",
              "data_steward": "",
              "database": null,
              "department": "",
              "description": null,
              "guid": "c607b80652995d2e49f125a9259e12d5",
              "level": "L3",
              "name": "azt3",
              "name_eng": "",
              "obs_bucket": null,
              "obs_encrypt_bucket": null,
              "ordinal": 1,
              "parent_guid": null,
              "path": "171abda634d44255961998b067bd2c40/azt1/azt2/BO000002",
              "qualified_name": "azt1.azt2.BO000002@Business.0833a5737480d53b2f25c010dc1a7b88-workspace-171abda634d44255961998b067bd2c40",
              "update_time": 1742202731840,
              "workspace": []
            }
          ],
          "code": "azt2",
          "create_time": 1742202722030,
          "data_owner": "",
          "data_steward": null,
          "database": null,
          "department": "",
          "description": "",
          "guid": "a71eaed2926a4d70989aee8e2f46c10c",
          "level": "L2",
          "name": "azt2",
          "name_eng": "",
          "obs_bucket": null,
          "obs_encrypt_bucket": null,
          "ordinal": 1,
          "parent_guid": null,
          "path": "171abda634d44255961998b067bd2c40/azt1/azt2",
          "qualified_name": "azt1.azt2@Business.0833a5737480d53b2f25c010dc1a7b88-workspace-171abda634d44255961998b067bd2c40",
          "update_time": 1742202722030,
          "workspace": []
        }
      ],
      "code": "azt1",
      "create_time": 1742202699735,
      "data_owner": "",
      "data_steward": "",
      "database": null,
      "department": "",
      "description": "",
      "guid": "be08ce18633486af69f8347dba126a47",
      "level": "L1",
      "name": "azt1",
      "name_eng": "",
      "obs_bucket": null,
      "obs_encrypt_bucket": null,
      "ordinal": 3,
      "parent_guid": null,
      "path": "171abda634d44255961998b067bd2c40/azt1",
      "qualified_name": "azt1@Business.0833a5737480d53b2f25c010dc1a7b88-workspace-171abda634d44255961998b067bd2c40",
      "update_time": 1742202699735,
      "workspace": []
    },
    {
      "alias": "",
      "business_meaning": "",
      "children": [
        {
          "alias": "",
          "business_meaning": "",
          "children": [
            {
              "alias": "",
              "business_meaning": null,
              "children": [],
              "code": "BO000000",
              "create_time": 1740560866403,
              "data_owner": "XX",
              "data_steward": "",
              "database": null,
              "department": "",
              "description": null,
              "guid": "9c49eaa02f963c8172ac55371008ec9c",
              "level": "L3",
              "name": "slf_test111",
              "name_eng": "",
              "obs_bucket": null,
              "obs_encrypt_bucket": null,
              "ordinal": 1,
              "parent_guid": null,
              "path": "171abda634d44255961998b067bd2c40/slf_test1/slf_test11/BO000000",
              "qualified_name": "slf_test1.slf_test11.BO000000@Business.0833a5737480d53b2f25c010dc1a7b88-workspace-171abda634d44255961998b067bd2c40",
              "update_time": 1740560866403,
              "workspace": []
            }
          ],
          "code": "slf_test11",
          "create_time": 1740560859135,
          "data_owner": "",
          "data_steward": "",
          "database": null,
          "department": "",
          "description": "",
          "guid": "bafbdd0c7642490dbee2856b0ca05e28",
          "level": "L2",
          "name": "slf_test11",
          "name_eng": "",
          "obs_bucket": null,
          "obs_encrypt_bucket": null,
          "ordinal": 1,
          "parent_guid": null,
          "path": "171abda634d44255961998b067bd2c40/slf_test1/slf_test11",
          "qualified_name": "slf_test1.slf_test11@Business.0833a5737480d53b2f25c010dc1a7b88-workspace-171abda634d44255961998b067bd2c40",
          "update_time": 1740560859135,
          "workspace": []
        }
      ],
      "code": "slf_test1",
      "create_time": 1740560848281,
      "data_owner": "",
      "data_steward": "",
      "database": null,
      "department": "",
      "description": "",
      "guid": "af2c213acc896685dcde6cde74feae7a",
      "level": "L1",
      "name": "slf_test1",
      "name_eng": "",
      "obs_bucket": null,
      "obs_encrypt_bucket": null,
      "ordinal": 1,
      "parent_guid": null,
      "path": "171abda634d44255961998b067bd2c40/slf_test1",
      "qualified_name": "slf_test1@Business.0833a5737480d53b2f25c010dc1a7b88-workspace-171abda634d44255961998b067bd2c40",
      "update_time": 1740560848281,
      "workspace": []
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
