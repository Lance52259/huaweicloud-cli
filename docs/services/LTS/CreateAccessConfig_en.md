# CreateAccessConfig

Create Log Access

- Service: LTS (LTS)
- API Version: v2
- Request: `POST /v3/{{project_id}}/lts/access-config`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --access_config_name
    required    string    body    Log Access Name
  --access_config_type
    required    string    body    Log access type. AGENT: host access type
  --log_info.log_group_id
    required    string    body    Log group ID
  --log_info.log_stream_id
    required    string    body    Log stream ID
  --access_config_detail.black_paths.[N]
    optional    array<string>    body    Collection path blocklist.
    1. The path must start with / or a letter:\\.
    2. The value cannot contain the following special characters: < > '|". The value cannot contain only slashes (/).
    3. The level-1 directory does not support the wildcard *. It cannot start with / * * / *.
    4. * * can appear only once.
  --access_config_detail.combine_stdout
    optional    boolean    body    -
  --access_config_detail.containerNameRegex
    optional    string    body    Regular expression matching of the Kubernetes container name. This parameter is used only when the CCE access type is used.
  --access_config_detail.custom_key_value.{*}
    optional    string    body    User-defined key-value pair: When configuring log access rules, you can configure user-defined key-value pair rules. After a log is reported, the tag data of each log contains user-defined key-value pair fields. The number of key-value pairs cannot exceed 20.
    The key length is limited to 128 characters. The allowed characters are a-z, A-Z, 0-9_-. The value length is limited to 1024 characters.
    If this parameter is transferred during modification, the original configuration is overwritten.
  --access_config_detail.excludeEnvs.{*}
    optional    string    body    Environment variable blocklist. A maximum of 30 environment variables can be created. The key names must be unique. This parameter is used only when the CCE access type is used.
  --access_config_detail.excludeEnvsLogical
    optional    string    body    K8S Environment variable blocklist. The value can be AND or OR. If this parameter is not set, the default value OR is used. Processing logic when multiple values exist. The value AND indicates that the value takes effect only when all values are met. The value OR indicates that the value takes effect only when one value is met.
  --access_config_detail.excludeK8sLabels.{*}
    optional    string    body    K8s label blocklist. A maximum of 30 K8s labels can be created. The key names must be unique. This parameter is used only when the CCE access type is used.
  --access_config_detail.excludeK8sLabelsLogical
    optional    string    body    K8S label blocklist. The value can be AND or OR. If this parameter is not configured, the default value OR is used. Processing logic when multiple values exist. The value AND indicates that the value takes effect only when all values are met. The value OR indicates that the value takes effect only when one value is met.
  --access_config_detail.excludeLabels.{*}
    optional    string    body    Container label blocklist. A maximum of 30 container labels can be created. The key names must be unique. This parameter is used only when the CCE access type is used.
  --access_config_detail.excludeLabelsLogical
    optional    string    body    Container label blocklist. The value can be AND or OR. If this parameter is not configured, the default value OR is used. Processing logic when multiple values exist. The value AND indicates that the value takes effect only when all values are met. The value OR indicates that the value takes effect only when one value is met.
  --access_config_detail.format.multi.mode
    optional    string    body    Single-line log. time: log time; regular: regular mode.
  --access_config_detail.format.multi.value
    optional    string    body    Log time.
    If mode is set to regular, enter a regular expression.
    When mode is set to time, the time wildcard is used to identify a log data record, and the time wildcard is used to match logs. The log printing time is displayed at the beginning of each line. If the time format in the log is 2019-01-01-01 23:59:59. The time wildcard should be YYYY-MM-DD hh:mm:ss . If the time format in the log is 19 - 1 - 1 23:59:59. The time wildcard is YY-M-D hh:mm:ss.
  --access_config_detail.format.single.mode
    optional    string    body    Single-line log. system: system time; wildcard: time wildcard.
  --access_config_detail.format.single.value
    optional    string    body    Log time.
    If mode is set to system, enter the current timestamp.
    When mode is set to wildcard, the time wildcard indicates that a log record is identified by the log print time, and the time wildcard is used to match logs. The log print time is displayed at the beginning of each line. If the time format in the log is 2019-01-01-01 23:59:59. The time wildcard should be YYYY-MM-DD hh:mm:ss . If the time format in the log is 19 - 1 - 1 23:59:59. The time wildcard is YY-M-D hh:mm:ss.
  --access_config_detail.includeEnvs.{*}
    optional    string    body    Environment variable trustlist. A maximum of 30 environment variables can be created. The key names must be unique. This parameter is used only when the CCE access type is used.
  --access_config_detail.includeEnvsLogical
    optional    string    body    K8S environment variable trustlist. The value can be AND or OR. If this parameter is not set, the default value OR is used. Processing logic when multiple values exist. The value AND indicates that the value takes effect only when all values are met. The value OR indicates that the value takes effect only when one value is met.
  --access_config_detail.includeK8sLabels.{*}
    optional    string    body    Kubernetes label trustlist. A maximum of 30 labels can be created. The key names must be unique. This parameter is used only when the CCE access type is used.
  --access_config_detail.includeK8sLabelsLogical
    optional    string    body    Kubernetes label trustlist. The value can be AND or OR. If this parameter is not configured, the default value OR is used. Processing logic when multiple values exist. The value AND indicates that the value takes effect only when all values are met. The value OR indicates that the value takes effect only when one value is met.
  --access_config_detail.includeLabels.{*}
    optional    string    body    Container label trustlist. A maximum of 30 container labels can be created. The key names must be unique. This parameter is used only when the CCE access type is used.
  --access_config_detail.includeLabelsLogical
    optional    string    body    Container label trustlist. The value can be AND or OR. If this parameter is not configured, the default value OR is used. Processing logic when multiple values exist. The value AND indicates that the value takes effect only when all values are met. The value OR indicates that the value takes effect only when one value is met.
  --access_config_detail.logEnvs.{*}
    optional    string    body    Environment variable log tag. A maximum of 30 environment variable log tags can be created. The key names must be unique. This parameter is used only when the CCE access type is used.
  --access_config_detail.logK8s.{*}
    optional    string    body    K8s label. A maximum of 30 K8s log labels can be created. The key names must be unique. This parameter is used only when the CCE access type is used.
  --access_config_detail.logLabels.{*}
    optional    string    body    Container label. A maximum of 30 container log labels can be created. The key names must be unique. This parameter is used only when the CCE access type is used.
  --access_config_detail.namespaceRegex
    optional    string    body    Regular expression matching of the Kubernetes namespace, which is used only when the CCE access type is used.
  --access_config_detail.pathType
    optional    string    body    CCE access type. This parameter is used only when the CCE access type is used.
  --access_config_detail.paths.[N]
    optional    array<string>    body    Collection path.
    1. The path must start with / or a letter:\\.
    2. The value cannot contain the following special characters: < > '|". The value cannot contain only slashes (/).
    3. The level-1 directory does not support the wildcard *. It cannot start with / * * / *.
    4. * * can appear only once.
    The container path and host path are mandatory in the CCE type, and are not required in the standard output.
    minLength：1
    maxLength：128
  --access_config_detail.podNameRegex
    optional    string    body    Regular expression matching of Kubernetes pods. This parameter is used only when the CCE access type is used.
  --access_config_detail.repeat_collect
    optional    boolean    body    Indicates whether to allow repeated collection of this file.
  --access_config_detail.stderr
    optional    boolean    body    Standard output switch:standard error switch. This parameter is used only when the CCE access type is used.
  --access_config_detail.stdout
    optional    boolean    body    Standard output switch. This parameter is used only when the CCE access type is used.
  --access_config_detail.system_fields.[N]
    optional    array<string>    body    Built-in system fields: When configuring log access rules, you can configure built-in system fields. After a log is reported, the tag data of each log contains system fields.
    The built-in fields of the host file are hostName, hostId, hostIP, pathFile, hostIPv6, category, collectTime, and __host_group__.
    The built-in fields of the K8S cluster container file are hostName, hostId, hostIP, pathFile, hostIPv6, clusterId, podName, appName, containerName, nameSpace, category, collectTime, __host_group__, and serviceID, podIp, clusterName, and workloadType
    If this parameter is transferred during modification, the original configuration is overwritten.
  --access_config_detail.windows_log_info.categorys.[N]
    optional    array<string>    body    Collects Windows event log types. Application: application system, System: system, Security: security, Setup: startup
  --access_config_detail.windows_log_info.event_level.[N]
    optional    array<string>    body    Indicates the event severity. The options are as follows: information: info; warning: alarm; error: error; critical: critical; verbose: verbose.
  --access_config_detail.windows_log_info.time_offset.offset
    optional    integer    body    Offset time.
    When unit is set to day, the value ranges from 1 to 7 days.
    When unit is set to hour, the value ranges from 1 to 168 hours.
    When unit is set to sec, the value ranges from 1 to 604800 seconds.
  --access_config_detail.windows_log_info.time_offset.unit
    optional    string    body    Offset time unit. day: day; hour: hour; sec: second.
  --access_config_tag.[N].key
    optional    string    body    -
  --access_config_tag.[N].value
    optional    string    body    -
  --access_config_type_source
    optional    string    body    Log Access Source of Self-built Software
  --application_id
    optional    string    body    ServiceStage application id
  --binary_collect
    optional    boolean    body    Binary collection
  --cluster_id
    optional    string    body    CCE cluster ID. This parameter is mandatory when the CCE type is used.
  --component_id.[N]
    optional    array<string>    body    ServiceStage component id
  --demo_fields.[N].field_name
    optional    string    body    The field name must be the same as that in keys.
  --demo_fields.[N].field_value
    optional    string    body    Field Value
  --demo_log
    optional    string    body    Sample Log
  --disable_labels_prefix
    optional    boolean    body    -
  --encoding_format
    optional    string    body    Encoding format. The default value is UTF-8.
  --environment_id
    optional    string    body    ServiceStage environment id
  --host_group_info.host_group_id_list.[N]
    optional    array<string>    body    Host group ID list
  --incremental_collect
    optional    boolean    body    Collection policy  incremental/full
  --log_split
    optional    boolean    body    Log splitting
  --processor_type
    optional    string    body    parser type
  --processors.[N].detail.dest_keys.[N]
    optional    array<string>    body    List of field names replaced by field renaming
  --processors.[N].detail.drop_keys.[N]
    optional    array<string>    body    List of deleted fields
  --processors.[N].detail.exclude.{*}
    optional    string    body    The key of the log filtering trustlist rule contains a maximum of 256 characters, and the value contains a maximum of 128 characters. The key must be unique.
  --processors.[N].detail.expand_connector
    optional    string    body    JSON parsing field name connector
  --processors.[N].detail.expand_depth
    optional    integer    body    JSON parsing depth. The default value is 1. The maximum value is 4.
  --processors.[N].detail.fields.{*}
    optional    string    body    List of added fields: <field name:field content >
  --processors.[N].detail.include.{*}
    optional    string    body    The key of the log filtering trustlist rule contains a maximum of 256 characters, and the value contains a maximum of 128 characters. The key must be unique.
  --processors.[N].detail.keep_source
    optional    boolean    body    Upload Original Logs
  --processors.[N].detail.keep_source_if_parse_error
    optional    boolean    body    Upload Parsing Failure Logs
  --processors.[N].detail.keys.[N]
    optional    array<string>    body    The field name list is the same as that of the field_name field.
  --processors.[N].detail.multi_line_regex
    optional    string    body    First Line Regular Expression
  --processors.[N].detail.regex
    optional    string    body    Regular expression parsing, This field is mandatory for a single-line full regular expression and for multiple-line full regular expressions.
  --processors.[N].detail.set_time
    optional    boolean    body    Indicates whether to enable the user-defined time function.
  --processors.[N].detail.source_format
    optional    string    body    User-defined time format
  --processors.[N].detail.source_key
    optional    string    body    User-defined time key field name.
  --processors.[N].detail.source_keys.[N]
    optional    array<string>    body    List of source field names for field renaming
  --processors.[N].detail.source_value
    optional    string    body    Customized time field value
  --processors.[N].detail.split_sep
    optional    string    body    The maximum length of a user-defined separator is 10 characters, and the maximum length of a user-defined character string is 30 characters.
  --processors.[N].detail.split_type
    optional    string    body    Delimiter type, char-custom character, special_char,invisible characters; string, user-defined character string
  --processors.[N].type
    optional    string    body    Parser Type  processor_regex:regular analysis; processor_split_string:word participator; processor_json:JSON parser type; processor_gotime:User-defined time type; processor_filter_regex:Log Filtering; processor_drop:Deleting a Field Type; processor_rename:Modifying a Field Type
  --recursive_depth
    optional    integer    body    -
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud LTS CreateAccessConfig --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud LTS CreateAccessConfig --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "access_config_detail": {
      "black_paths": [
        {}
      ],
      "combine_stdout": true,
      "containerNameRegex": "value",
      "custom_key_value": {
        "{*}": "value"
      },
      "excludeEnvs": {
        "{*}": "value"
      },
      "excludeEnvsLogical": "value",
      "excludeK8sLabels": {
        "{*}": "value"
      },
      "excludeK8sLabelsLogical": "value",
      "excludeLabels": {
        "{*}": "value"
      },
      "excludeLabelsLogical": "value",
      "format": {
        "multi": {
          "mode": "value",
          "value": "value"
        },
        "single": {
          "mode": "value",
          "value": "value"
        }
      },
      "includeEnvs": {
        "{*}": "value"
      },
      "includeEnvsLogical": "value",
      "includeK8sLabels": {
        "{*}": "value"
      },
      "includeK8sLabelsLogical": "value",
      "includeLabels": {
        "{*}": "value"
      },
      "includeLabelsLogical": "value",
      "logEnvs": {
        "{*}": "value"
      },
      "logK8s": {
        "{*}": "value"
      },
      "logLabels": {
        "{*}": "value"
      },
      "namespaceRegex": "value",
      "pathType": "value",
      "paths": [
        {}
      ],
      "podNameRegex": "value",
      "repeat_collect": true,
      "stderr": true,
      "stdout": true,
      "system_fields": [
        {}
      ],
      "windows_log_info": {
        "categorys": [
          {}
        ],
        "event_level": [
          {}
        ],
        "time_offset": {
          "offset": 1,
          "unit": "value"
        }
      }
    },
    "access_config_name": "value",
    "access_config_tag": [
      {
        "key": "value",
        "value": "value"
      }
    ],
    "access_config_type": "value",
    "access_config_type_source": "value",
    "application_id": "value",
    "binary_collect": true,
    "cluster_id": "value",
    "component_id": [
      {}
    ],
    "demo_fields": [
      {
        "field_name": "value",
        "field_value": "value"
      }
    ],
    "demo_log": "value",
    "disable_labels_prefix": true,
    "encoding_format": "value",
    "environment_id": "value",
    "host_group_info": {
      "host_group_id_list": [
        {}
      ]
    },
    "incremental_collect": true,
    "log_info": {
      "log_group_id": "value",
      "log_stream_id": "value"
    },
    "log_split": true,
    "processor_type": "value",
    "processors": [
      {
        "detail": {
          "dest_keys": [
            {}
          ],
          "drop_keys": [
            {}
          ],
          "exclude": {
            "{*}": "value"
          },
          "expand_connector": "value",
          "expand_depth": 1,
          "fields": {
            "{*}": "value"
          },
          "include": {
            "{*}": "value"
          },
          "keep_source": true,
          "keep_source_if_parse_error": true,
          "keys": [
            {}
          ],
          "multi_line_regex": "value",
          "regex": "value",
          "set_time": true,
          "source_format": "value",
          "source_key": "value",
          "source_keys": [
            {}
          ],
          "source_value": "value",
          "split_sep": "value",
          "split_type": "value"
        },
        "type": "value"
      }
    ],
    "recursive_depth": 1
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud LTS CreateAccessConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "access_config_detail": {
    "containerNameRegex": "container-1",
    "format": {
      "single": {
        "mode": "system",
        "value": "1678969382000"
      }
    },
    "namespaceRegex": "default",
    "pathType": "container_stdout",
    "paths": [],
    "podNameRegex": "mystdout-6d7458d77c-rhjcc",
    "stderr": true,
    "stdout": true
  },
  "access_config_id": "03b16999-95cf-453b-9668-7aa1fafa564e",
  "access_config_name": "myapinew32Y",
  "access_config_tag": [
    {
      "key": "my01",
      "value": "001"
    },
    {
      "key": "my02",
      "value": "002"
    }
  ],
  "access_config_type": "K8S_CCE",
  "binary_collect": true,
  "create_time": 1685626665176,
  "log_info": {
    "log_group_id": "9575cb24-290c-478e-a5db-88d6d1dc513b",
    "log_group_name": "my-group",
    "log_stream_id": "eea03c27-e041-4bec-bd03-6afa10a6561a",
    "log_stream_name": "lts-topic-cceapi"
  },
  "log_split": true
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "LTS.1807",
  "error_msg": "Invalid access config name"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "LTS.0010",
  "error_msg": "The system encountered an internal error"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
