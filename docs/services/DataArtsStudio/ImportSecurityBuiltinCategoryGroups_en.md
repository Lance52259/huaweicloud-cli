# ImportSecurityBuiltinCategoryGroups

This API is used to import a preset classification.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `POST /v1/{{project_id}}/security/data-category/import-builtin-category`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    required    string    header    Request language
    * zh-cn: Chinese
    * en-us: English
  --workspace
    required    string    header    workspace message
  --rule_secrecy_level_list.[N].builtin_rule_id
    optional    string    body    ID of the built-in rule template
  --rule_secrecy_level_list.[N].secrecy_level
    optional    string    body    Security level ID. For details about how to obtain it, see [Obtaining the Data Security Level](ListSecuritySecrecyLevels.xml).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DataArtsStudio ImportSecurityBuiltinCategoryGroups --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio ImportSecurityBuiltinCategoryGroups --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "rule_secrecy_level_list": [
      {
        "builtin_rule_id": "string",
        "secrecy_level": "string"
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
hcloud DataArtsStudio ImportSecurityBuiltinCategoryGroups --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  result.[N].import_status
    string    Import status.
    * success: successful
    * failed: failed
  result.[N].import_error_message
    string    Import error cause
  result.[N].rule_result.[N].import_status
    string    Import status.
    * success: successful
    * failed: failed
  result.[N].rule_result.[N].import_error_message
    string    Import error cause
  result.[N].rule_result.[N].uuid
    string    ID of the built-in rule template
  result.[N].rule_result.[N].import_data_classification_rule.uuid
    string    Data identification rule ID
  result.[N].rule_result.[N].import_data_classification_rule.classification_type
    string    Identification rule type
    * BUILTIN: built-in rule
    * CUSTOM: custom rule
  result.[N].rule_result.[N].import_data_classification_rule.secrecy_level
    string    Data security level ID
  result.[N].rule_result.[N].import_data_classification_rule.name
    string    Data identification rule name
  result.[N].rule_result.[N].import_data_classification_rule.enable
    boolean    Enabled or not
  result.[N].rule_result.[N].import_data_classification_rule.method
    string    Identification rule type
    * NONE
    * REGULAR: regular expression
    * DEFAULT
  result.[N].rule_result.[N].import_data_classification_rule.description
    string    Description
  result.[N].rule_result.[N].import_data_classification_rule.category_id
    string    Data classification ID
  result.[N].rule_result.[N].import_data_classification_rule.builtin_rule_id
    string    ID of the preset rule
  result.[N].rule_result.[N].import_data_classification_rule.updated_by
    string    Updater
  result.[N].rule_result.[N].import_data_classification_rule.update_at
    integer    Update time
  result.[N].rule_result.[N].import_data_classification_rule.created_by
    string    Creator
  result.[N].rule_result.[N].import_data_classification_rule.create_at
    integer    Creation time
  result.[N].rule_result.[N].rule_name
    string    Data identification rule name
  result.[N].rule_result.[N].rule_type
    string    Data identification rule type.
    * REGEX: regular expression
    * KEYWORD: keyword
  result.[N].rule_result.[N].rule_desc
    string    Rule description
  result.[N].rule_result.[N].rule_name_en
    string    Name
  result.[N].rule_result.[N].rule_desc_en
    string    Description
  result.[N].rule_result.[N].country
    string    Region to which the rule belongs
  result.[N].uuid
    string    Data classification ID
  result.[N].name
    string    Data classification name
  result.[N].description
    string    Data classification description
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": [
    {
      "children": [],
      "description": null,
      "import_error_message": null,
      "import_status": "success",
      "name": "Personal information",
      "rule_result": [
        {
          "country": "China",
          "import_data_classification_rule": {
            "builtin_rule_id": "a5adcb7a81f011e9a870765a9db3b202",
            "category_id": "d4e8d3a67f984bc49907046e8fe37db0",
            "classification_type": "BUILTIN",
            "create_at": 1716773669838,
            "created_by": "user1",
            "description": "ID card number in (China)",
            "enable": true,
            "method": "DEFAULT",
            "name": "ID_Card_Number_(China)",
            "secrecy_level": "8a9481b68f7a96e7018fb7ae6814021b",
            "update_at": 1716773669838,
            "updated_by": "user1",
            "uuid": "8a9481b68f7a96e7018fb7af4bce0221"
          },
          "import_error_message": null,
          "import_status": "success",
          "rule_desc_en": "ID card number in (China)",
          "rule_name_en": "ID_Card_Number_(China)",
          "rule_type": "REGEX",
          "uuid": "a5adcb7a81f011e9a870765a9db3b202"
        }
      ],
      "uuid": "17fc7b0053c246518ade09feca480000"
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DLS.1000",
  "error_msg": "process failed"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
