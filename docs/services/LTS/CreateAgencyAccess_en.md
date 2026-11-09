# CreateAgencyAccess

Creating Cross-Account Log Access

- Service: LTS (LTS)
- API Version: v2
- Request: `POST /v2.0/{{project_id}}/lts/createAgencyAccess`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --preview_agency_list.[N].agency_access_type
    required    string    body    Log Access Type
  --preview_agency_list.[N].agency_domain_name
    required    string    body    Agency Account Name
  --preview_agency_list.[N].agency_log_access
    required    string    body    Cross-Account Log Access Configuration Name
  --preview_agency_list.[N].agency_name
    required    string    body    Agency Name
  --preview_agency_list.[N].agency_project_id
    required    string    body    Entrusted project ID.
  --preview_agency_list.[N].be_agency_project_id
    required    string    body    Entrusted project ID.
  --preview_agency_list.[N].log_agencyGroup_id
    required    string    body    Specifies the ID of an agency log group.
  --preview_agency_list.[N].log_agencyGroup_name
    required    string    body    Agency Log Group Name
  --preview_agency_list.[N].log_agencyStream_id
    required    string    body    Specifies the ID of an agency log stream.
  --preview_agency_list.[N].log_agencyStream_name
    required    string    body    Agency Log Stream Name
  --preview_agency_list.[N].log_beAgencygroup_id
    required    string    body    ID of the entrusted log group.
  --preview_agency_list.[N].log_beAgencygroup_name
    required    string    body    Delegated Log Group Name
  --preview_agency_list.[N].log_beAgencystream_id
    required    string    body    ID of the entrusted log stream.
  --preview_agency_list.[N].log_beAgencystream_name
    required    string    body    Delegated Log Stream Name
  --preview_agency_list.[N].agency_accessConfig_id
    optional    string    body    Cross-account log ingestion config ID
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud LTS CreateAgencyAccess --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud LTS CreateAgencyAccess --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "preview_agency_list": [
      {
        "agency_accessConfig_id": "value",
        "agency_access_type": "value",
        "agency_domain_name": "value",
        "agency_log_access": "value",
        "agency_name": "value",
        "agency_project_id": "value",
        "be_agency_project_id": "value",
        "log_agencyGroup_id": "value",
        "log_agencyGroup_name": "value",
        "log_agencyStream_id": "value",
        "log_agencyStream_name": "value",
        "log_beAgencygroup_id": "value",
        "log_beAgencygroup_name": "value",
        "log_beAgencystream_id": "value",
        "log_beAgencystream_name": "value"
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
hcloud LTS CreateAgencyAccess --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "access_config_id": "e929f40e-d1cf-4d59-b656-a2995cbd3229",
    "access_config_name": "rule_lb30",
    "access_config_type": "AGENCYACCESS",
    "agency_log_access": {
      "agency_accessConfig_id": "e929f40e-d1cf-4d59-b656-a2995cbd3229",
      "agency_access_type": "AGENCYACCESS",
      "agency_domain_name": "paas_aom_z00418070_01",
      "agency_log_access": "rule_lb30",
      "agency_name": "wenshufeng",
      "agency_project_id": "a0a12b069ab4491185d7cf26c3e86ada",
      "be_agency_project_id": "2a473356cca5487f8373be891bffc1cf",
      "log_agencyGroup_id": "f06cbfa0-7243-4031-9380-ae0465bd3997",
      "log_agencyGroup_name": "lts-group-sgq",
      "log_agencyStream_id": "beb169ff-e6e9-4bea-8e77-50afdec74071",
      "log_agencyStream_name": "lts-topic-bug",
      "log_beAgencygroup_id": "1e749063-d9f5-474f-a537-00cad4e9a108",
      "log_beAgencygroup_name": "lts-group-sgqECS",
      "log_beAgencystream_id": "36ce06b0-c6bf-436d-9abe-39de86da28bb",
      "log_beAgencystream_name": "lts-topic-ECS"
    },
    "binary_collect": false,
    "create_time": 1694400753168,
    "group_id": "1e749063-d9f5-474f-a537-00cad4e9a108",
    "hostGroupNum": 0,
    "hostNum": 0,
    "host_group_info_list": [],
    "host_rule_info": {
      "black_paths": [],
      "pathType": "host_file",
      "paths": [],
      "stderr": false,
      "stdout": false
    },
    "id": "",
    "indexId": "",
    "key": "",
    "log_group_name": "lts-group-sgqECS",
    "log_split": false,
    "log_stream_id": "36ce06b0-c6bf-436d-9abe-39de86da28bb",
    "log_stream_name": "lts-topic-ECS",
    "pathNum": 0,
    "project_id": "2a473356cca5487f8373be891bffc1cf",
    "tag_list": []
  }
]
```
### Error response example (HTTP 400)

```json
{
  "message": {
    "code": "LTS.0420",
    "details": "Agency not existed, check domain name and agency name"
  }
}
```
### Error response example (HTTP 500)

```json
{
  "message": {
    "code": "LTS.0010",
    "details": "The system encountered an internal error"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
