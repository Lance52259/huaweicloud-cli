# ShowDataSets

Asset Search

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `POST /v3/{{project_id}}/datamap/entities/search`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance
    required    string    header    Instance id
  --limit
    required    integer    body    Pagination displays the number of results returned per page. default value 100
  --offset
    required    integer    body    offset, default value 0
  --facets.[N]
    optional    array<string>    body    list of conditional parameters
  --filter.attribute
    optional    string    body    Filter attribute dimensions,values:typeName,base.DataAsset.sourceType,classifications.name,tags.name,securityLevel.name,workspaceId
  --filter.condition
    optional    string    body    condition,values AND,OR
  --filter.operator
    optional    string    body    operator, values:EQ,IN
  --filter.value.[N]
    optional    array<string>    body    Attribute filter value changes according to attribute. If attribute is data source: base.DataAsset.sourceType, the value can be dws、hive]
  --owner
    optional    string    body    owner
  --query
    optional    string    body    query keywords
  --query_privilege
    optional    boolean    body    query privilege,default value false
  --relationship_attributes.[N]
    optional    array<string>    body    Relationship property
  --sort.[N].attribute
    optional    string    body    attribute
  --sort.[N].order
    optional    string    body    order
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DataArtsStudio ShowDataSets --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio ShowDataSets --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "facets": [
      {}
    ],
    "filter": {
      "attribute": "base.DataAsset.sourceType",
      "condition": "OR",
      "operator": "IN",
      "value": [
        {}
      ]
    },
    "limit": 0,
    "offset": 0,
    "owner": "string",
    "query": "string",
    "query_privilege": true,
    "relationship_attributes": [
      {}
    ],
    "sort": [
      {
        "attribute": "string",
        "order": "string"
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DataArtsStudio ShowDataSets --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  count
    number    count
  entities.[N].version
    number    version
  entities.[N].relationship_attributes
    object    relationship attributes
  entities.[N].super_type_names.[N]
    array<string>    super type names
  entities.[N].business_attributes
    object    business attributes
  entities.[N].multi_attributes
    object    multi attributes
  entities.[N].privilege_info.privileges.[N]
    array<string>    privileges
  entities.[N].privilege_info.inherit_privileges.[N]
    array<string>    inherit privileges
  entities.[N].extended_attributes
    object    extended attributes
  entities.[N].guid
    string    guid
  entities.[N].type_name
    string    type name
  entities.[N].type_display_name
    string    type display name
  entities.[N].display_text
    string    display text
  entities.[N].attributes
    object    attributes
  entities.[N].updated_attributes.[N]
    array<string>    updated attributes
  entities.[N].project_id
    string    project id
  entities.[N].domain_id
    string    domain id
  entities.[N].instance_id.[N]
    array<string>    instance id
  entities.[N].workspace_id.[N]
    array<string>    workspace id
  entities.[N].status
    string    status
  entities.[N].created_by
    string    createdBy
  entities.[N].updated_by
    string    updatedBy
  entities.[N].create_time
    string    createTime
  entities.[N].update_time
    string    updateTime
  facets.[N]
    array<object>    facets
  metrics
    object    metrics
  referred_entities
    object    referred entities
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "cout": 1234,
  "entities": [
    {
      "attributes": {
        "baseType": "Source",
        "catalogId": "",
        "click_through": 10,
        "clusterId": "",
        "createTime": "2022-12-09T01:59:42.319+00:00",
        "description": "This temp entity was generated from DLF lineage service",
        "favorites_count": 0,
        "host": "",
        "id": "f9338475eb8c4cbda61b85c05908a432",
        "is_favorite": 0,
        "name": "dws_4autotest1_nomodify",
        "owner": "username",
        "path": "",
        "port": 8000,
        "projectId": "",
        "qualifiedName": "dws@a96be22c-77f3-46ea-96ab-c8913052ec7d",
        "sourceType": "dws",
        "workspaceVsId": {}
      },
      "business_attributes": {
        "businessName": {
          "confidence": 1,
          "confirmed": true,
          "name": "dws0505"
        }
      },
      "click_through": 10,
      "create_time": "2023-05-17T06:32:00.511+00:00",
      "display_text": "dws0505",
      "domain_id": 123456,
      "extended_attributes": {},
      "favorite_count": 0,
      "guid": "a14d047e-3d67-4f71-90f0-53b6759a7fa5",
      "instance_id": [
        "123456"
      ],
      "multi_attributes": {
        "tags": [
          {
            "confidence": 1,
            "confirmed": false,
            "name": "ss"
          }
        ]
      },
      "privilege_info": {
        "inherit_privileges": [],
        "privileges": []
      },
      "project_id": 123456,
      "status": "ACTIVE",
      "super_type_names": [
        "base.Asset",
        "base.Infrastructure"
      ],
      "type_display_name": "dataSource",
      "type_name": "dataasset.Source",
      "update_time": "2023-05-17T06:32:00.511+00:00",
      "updated_by": "username",
      "version": 0,
      "workspace_id": [
        "123456"
      ]
    }
  ],
  "facets": [
    {
      "typeName": [
        {
          "aggregation": 0,
          "children": [],
          "count": 816,
          "id": "dataasset.Table",
          "value": "dataasset.Table"
        },
        {
          "aggregation": 0,
          "children": [],
          "count": 103,
          "id": "dlm.API",
          "value": "dlm.API"
        }
      ]
    },
    {
      "base.DataAsset.sourceType": [
        {
          "aggregation": 0,
          "children": [],
          "count": 1,
          "id": "dli",
          "value": "dli"
        },
        {
          "aggregation": 0,
          "children": [],
          "count": 1,
          "id": "hive",
          "value": "hive"
        }
      ]
    },
    {
      "classifications.name": [
        {
          "aggregation": 0,
          "children": [],
          "count": 2,
          "id": "01d1d582b14c4dfe8ebe53b15d88ffc2/c1549ae148144a37b219344892a5568f",
          "value": "01d1d582b14c4dfe8ebe53b15d88ffc2/c1549ae148144a37b219344892a5568f"
        },
        {
          "aggregation": 0,
          "children": [],
          "count": 2,
          "id": "01d1d582b14c4dfe8ebe53b15d88ffc2/e1893cd5baf34182b9d2e2728a02a2a8",
          "value": "01d1d582b14c4dfe8ebe53b15d88ffc2/e1893cd5baf34182b9d2e2728a02a2a8"
        }
      ]
    },
    {
      "tags.name": [
        {
          "aggregation": 0,
          "children": [],
          "count": 2,
          "id": "tag_testmLEi",
          "value": "tag_testmLEi"
        },
        {
          "aggregation": 0,
          "children": [],
          "count": 2,
          "id": "ss",
          "value": "ss"
        }
      ]
    },
    {
      "securityLevel.name": [
        {
          "aggregation": 0,
          "children": [],
          "count": 2,
          "id": "8a9480037c747038017c77363e510000",
          "value": "8a9480037c747038017c77363e510000"
        }
      ]
    },
    {
      "workspaceId": [
        {
          "aggregation": 0,
          "children": [],
          "count": 1234,
          "id": "1b59d3c777ad4d619b89eeac4f3cce87",
          "value": "1b59d3c777ad4d619b89eeac4f3cce87"
        }
      ]
    },
    {
      "category.path": [
        {
          "aggregation": 0,
          "children": [],
          "count": 1234,
          "id": "eeb055e69c624311b6b9cfee89a4ec70/ceshi_test",
          "value": "ceshi_test"
        },
        {
          "aggregation": 0,
          "children": [
            {
              "aggregation": 0,
              "children": [
                {
                  "aggregation": 0,
                  "children": [],
                  "count": 1234,
                  "id": "1b59d3c777ad4d619b89eeac4f3cce87/ss/ss/dd",
                  "value": "dd"
                }
              ],
              "count": 1234,
              "id": "1b59d3c777ad4d619b89eeac4f3cce87/ss/ss",
              "value": "ss"
            }
          ],
          "count": 1234,
          "id": "1b59d3c777ad4d619b89eeac4f3cce87/ssss",
          "value": "ssss"
        }
      ]
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
