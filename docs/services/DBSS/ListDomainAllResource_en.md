# ListDomainAllResource

This API is used to obtain the resource list via SecMaster connector.

- Service: DBSS (DBSS)
- API Version: v1
- Request: `GET /v1/resource-manager/domains/{{domain_id}}/all-resources/{{region_id}}/{{resource_type}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_id
    required    string    path    **Definition**
    Account ID. Obtain the value by calling the IAM API for querying IAM user details.
    **Constraints**
    N/A
    **Range**
    The value is subject to the IAM API for querying IAM user details.
    **Default value**
    N/A
  --region_id
    required    string    path    **Definition**
    Use the current region ID.
    **Constraints**
    N/A
    **Range**
    Use the current region ID.
    **Default value**
    Use the current region ID.
  --resource_type
    required    string    path    **Definition**
    Resource type.
    **Constraints**
    N/A
    **Range**
     - cloudservers: audit
     - dbEncrypt: encryption
     - dbOm: O&M
    **Default value**
    N/A
  --limit
    optional    integer    query    **Definition**
    Page size
    **Constraints**
    Positive integer
    **Range**
    Greater than 0 and less than or equal to 100
    **Default value**
     100
  --marker
    optional    string    query    **Definition**
    Next page marker
    **Constraints**
    The value is subject to the response returned by the list query API.
    **Range**
     N/A
    **Default value**
     N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DBSS ListDomainAllResource --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DBSS ListDomainAllResource --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "domain_id": "value",
    "region_id": "value",
    "resource_type": "value"
  },
  "query": {
    "limit": 1,
    "marker": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DBSS ListDomainAllResource --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  page_info.current_count
    integer    Current page size.
  page_info.next_marker
    string    Next page marker
  resources.[N].tags.[N].key
    string    Tag key
  resources.[N].tags.[N].value
    string    Tag value
  resources.[N].affected_resources.[N].affected_attached_domain_id
    string    Protected object account ID
  resources.[N].affected_resources.[N].affected_attached_project_id
    string    Protected object project ID
  resources.[N].affected_resources.[N].affected_head.alias
    string    Database instance alias
  resources.[N].affected_resources.[N].affected_head.datastore.type
    string    Database type.
  resources.[N].affected_resources.[N].affected_head.datastore.version
    string    Database version
  resources.[N].affected_resources.[N].affected_head.db_ip
    string    Database IP address
  resources.[N].affected_resources.[N].affected_head.db_name
    string    Database name.
  resources.[N].affected_resources.[N].affected_head.db_port
    string    Database port
  resources.[N].affected_resources.[N].affected_head.db_user_list.[N].user_name
    string    Username.
  resources.[N].affected_resources.[N].affected_head.db_user_list.[N].user_permission
    string    User permissions
  resources.[N].affected_resources.[N].affected_head.provider
    string    Cloud service name, for example, RDS
  resources.[N].affected_resources.[N].affected_head.rds_id
    string    RDS database ID
  resources.[N].affected_resources.[N].affected_head.status
    string    Database status
  resources.[N].affected_resources.[N].affected_head.type
    string    Database type.
  resources.[N].affected_resources.[N].affected_properties
    object    Resource extension information.
  resources.[N].affected_resources.[N].affected_protected_id
    string    Unique ID of the protected (affected) object in the defense system.
  resources.[N].affected_resources.[N].affected_subtype
    string    Protected (affected) object subtype. The value is fixed to DB.
  resources.[N].affected_resources.[N].affected_type
    string    Protected (affected) object type. The value is fixed to Data.
  resources.[N].affected_resources.[N].affected_urn
    string    Protected object URN
  resources.[N].affected_resources.[N].affected_urnext
    string    Protected object URN extension
  resources.[N].affected_resources.[N].affected_value
    string    Value of the protected (affected) object. The value is the same as that of affectedProtectedId for on-premises databases and is not transferred for cloud databases.
  resources.[N].create_time
    string    Creation time
  resources.[N].description
    string    Resource description
  resources.[N].environment.domain_id
    string    Account ID.
  resources.[N].environment.ep_id
    string    Enterprise project ID
  resources.[N].environment.ep_name
    string    Enterprise project name
  resources.[N].environment.project_id
    string    Project ID.
  resources.[N].environment.region_id
    string    regionID
  resources.[N].name
    string    Resource name.
  resources.[N].provider
    string    Cloud service. The value is dbss.
  resources.[N].resource_id
    string    Resource ID.
  resources.[N].security_group_id
    string    Security group ID.
  resources.[N].subnet_id
    string    Subnet ID.
  resources.[N].type
    string    Resource type. The options are as follows:
      - cloudservers: audit
      - dbEncrypt: encryption
      - dbOm: O&M
  resources.[N].update_time
    string    Update time
  resources.[N].urn
    string    Resource URN.
  resources.[N].urnext
    string    Resource URN extension
  resources.[N].vpc_id
    string    VPC ID
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "page_info": {
    "current_count": 10,
    "next_marker": "nextid"
  },
  "resources": [
    {
      "affected_resources": [
        {
          "affected_attached_domain_id": "string",
          "affected_attached_project_id": "string",
          "affected_head": {
            "alias": "string",
            "datastore": {
              "type": "string",
              "version": "string"
            },
            "db_ip": "string",
            "db_name": "string",
            "db_port": "string",
            "db_user_list": [
              {
                "user_name": "string",
                "user_permission": "string"
              }
            ],
            "provider": "string",
            "rds_id": "string",
            "status": "string",
            "type": "string"
          },
          "affected_properties": {},
          "affected_protected_id": "string",
          "affected_subtype": "string",
          "affected_type": "string",
          "affected_urn": "string",
          "affected_urnext": "string",
          "affected_value": "string"
        }
      ],
      "create_time": "string",
      "description": "string",
      "environment": {
        "domain_id": "string",
        "ep_id": "string",
        "ep_name": "string",
        "project_id": "string",
        "region_id": "string"
      },
      "name": "DBSS-001",
      "provider": "dbss",
      "resource_id": "asdfasd-asdfasd-asdfas-asdfas",
      "security_group_id": "asdfasd-ddddadfa-asdfasd-asdfas",
      "subnet_id": "string",
      "tags": [
        {
          "key": "string",
          "value": "string"
        }
      ],
      "type": "string",
      "update_time": "string",
      "urn": "string",
      "urnext": "string",
      "vpc_id": "string"
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "details": [
    {
      "error_code": "DBSS.00112233",
      "error_msg": "DBSS.00112233"
    }
  ],
  "encoded_authorization_message": "DBSS.00112233",
  "error_code": "DBSS.10020100",
  "error_msg": "DBSS.00112233"
}
```
### Error response example (HTTP 401)

```json
{
  "details": [
    {
      "error_code": "DBSS.00112233",
      "error_msg": "DBSS.00112233"
    }
  ],
  "encoded_authorization_message": "DBSS.00112233",
  "error_code": "DBSS.10020100",
  "error_msg": "DBSS.00112233"
}
```
### Error response example (HTTP 403)

```json
{
  "details": [
    {
      "error_code": "DBSS.00112233",
      "error_msg": "DBSS.00112233"
    }
  ],
  "encoded_authorization_message": "DBSS.00112233",
  "error_code": "DBSS.10020100",
  "error_msg": "DBSS.00112233"
}
```
### Error response example (HTTP 500)

```json
{
  "details": [
    {
      "error_code": "DBSS.00112233",
      "error_msg": "DBSS.00112233"
    }
  ],
  "encoded_authorization_message": "DBSS.00112233",
  "error_code": "DBSS.10020100",
  "error_msg": "DBSS.00112233"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
