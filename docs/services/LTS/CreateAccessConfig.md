# CreateAccessConfig

创建日志接入

- 云服务：LTS（LTS）
- 接口版本：v2
- 请求方式：`POST /v3/{{project_id}}/lts/access-config`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --access_config_name
    required    string    body    日志接入名称。
    满足正则表达式：^(?!\.)(?!_)(?!.*?\.$)[\u4e00-\u9fa5a-zA-Z0-9-_.]{1,64}$
  --access_config_type
    required    string    body    日志接入类型。AGENT：ECS接入,K8S_CCE:CCE接入
  --log_info.log_group_id
    required    string    body    日志组ID
  --log_info.log_stream_id
    required    string    body    日志流ID
  --access_config_detail.black_paths.[N]
    optional    array<string>    body    采集路径黑名单。
    1. 路径必须以/或者字母:\\开头
    2. 不能包含特殊字符<> ' | " 且不能只输入/
    3. 第一级目录不支持通配符*：不能以/**   /*开头
    4.**只能出现一次
    最小长度：1
    最大长度：128
  --access_config_detail.combine_stdout
    optional    boolean    body    **参数解释：**
    云容器引擎CCE应用日志接入时，是否将标准输出和标准错误采集到同一个文件。
    **取值范围：**
    - true：将标准输出和标准错误采集到同一个文件（stdout.log）。
    - false：将标准输出和标准错误采集到不同的文件（stdout.log和stderr.log）。
  --access_config_detail.containerNameRegex
    optional    string    body    K8s 容器名称正则匹配，仅CCE接入类型时使用
  --access_config_detail.custom_key_value.{*}
    optional    string    body    自定义键值对：配置日志接入规则时，可以配置自定义键值对规则，上报日志后，每条日志数据的标签数据中将会有用户自定义的键值对字段，键值对数量不超过20
    键的长度限制为128，允许的字符有a-zA-Z0-9_-
    值的长度限制为1024
  --access_config_detail.excludeEnvs.{*}
    optional    string    body    环境变量黑名单，最多支持创建30个，keyname不支持重名，仅CCE接入类型时使用
  --access_config_detail.excludeEnvsLogical
    optional    string    body    环境变量黑名单，可选为AND，OR，不配置时默认为OR；当存在多个值时的处理逻辑，AND表示同时满足才会生效，OR表示有一项满足就会生效
  --access_config_detail.excludeK8sLabels.{*}
    optional    string    body    K8s Label黑名单，最多支持创建30个，keyname不支持重名，仅CCE接入类型时使用
  --access_config_detail.excludeK8sLabelsLogical
    optional    string    body    K8S Label黑名单，可选为AND，OR，不配置时默认为OR；当存在多个值时的处理逻辑，AND表示同时满足才会生效，OR表示有一项满足就会生效
  --access_config_detail.excludeLabels.{*}
    optional    string    body    容器 Label黑名单，最多支持创建30个，keyname不支持重名，仅CCE接入类型时使用
  --access_config_detail.excludeLabelsLogical
    optional    string    body    容器 Label黑名单，可选为AND，OR，不配置时默认为OR；当存在多个值时的处理逻辑，AND表示同时满足才会生效，OR表示有一项满足就会生效
  --access_config_detail.format.multi.mode
    optional    string    body    单行日志。time：日志时间，regular：正则模式。
  --access_config_detail.format.multi.value
    optional    string    body    日志时间。
    当mode为"regular"，则输入正则表达式
    当mode为"time"，则时间通配符：用日志打印时间来标识一条日志数据，通过时间通配符来匹配日志，每条日志的行首显示日志的打印时间；如果日志中的时间格式为：2019-01-01 23:59:59，时间通配符应该填写为：YYYY-MM-DD hh:mm:ss；如果日志中的时间格式为：19-1-1 23:59:59，时间通配符应该填写为：YY-M-D hh:mm:ss
  --access_config_detail.format.single.mode
    optional    string    body    单行日志。system：系统时间，wildcard：时间通配符。
  --access_config_detail.format.single.value
    optional    string    body    日志时间。
    当mode为”system”，则填入当前时间戳。
    当mode为"wildcard"，则时间通配符：用日志打印时间来标识一条日志数据，通过时间通配符来匹配日志，每条日志的行首显示日志的打印时间；如果日志中的时间格式为：2019-01-01 23:59:59，时间通配符应该填写为：YYYY-MM-DD hh:mm:ss；如果日志中的时间格式为：19-1-1 23:59:59，时间通配符应该填写为：YY-M-D hh:mm:ss
  --access_config_detail.includeEnvs.{*}
    optional    string    body    环境变量白名单，最多支持创建30个，keyname不支持重名，仅CCE接入类型时使用
  --access_config_detail.includeEnvsLogical
    optional    string    body    环境变量白名单，可选为AND，OR，不配置时默认为OR；当存在多个值时的处理逻辑，AND表示同时满足才会生效，OR表示有一项满足就会生效
  --access_config_detail.includeK8sLabels.{*}
    optional    string    body    K8s Label白名单，最多支持创建30个，keyname不支持重名，仅CCE接入类型时使用
  --access_config_detail.includeK8sLabelsLogical
    optional    string    body    K8S Label白名单，可选为AND，OR，不配置时默认为OR；当存在多个值时的处理逻辑，AND表示同时满足才会生效，OR表示有一项满足就会生效
  --access_config_detail.includeLabels.{*}
    optional    string    body    容器 Label白名单，最多支持创建30个，keyname不支持重名，仅CCE接入类型时使用
  --access_config_detail.includeLabelsLogical
    optional    string    body    容器 Label白名单，可选为AND，OR，不配置时默认为OR；当存在多个值时的处理逻辑，AND表示同时满足才会生效，OR表示有一项满足就会生效
  --access_config_detail.logEnvs.{*}
    optional    string    body    环境变量日志标签，最多支持创建30个，keyname不支持重名，仅CCE接入类型时使用
  --access_config_detail.logK8s.{*}
    optional    string    body    K8s Label日志标签，最多支持创建30个，keyname不支持重名，仅CCE接入类型时使用
  --access_config_detail.logLabels.{*}
    optional    string    body    容器 Label日志标签，最多支持创建30个，keyname不支持重名，仅CCE接入类型时使用
  --access_config_detail.namespaceRegex
    optional    string    body    K8s Namespace正则匹配，仅CCE接入类型时使用
  --access_config_detail.pathType
    optional    string    body    CCE接入类型，仅CCE接入类型时使用
  --access_config_detail.paths.[N]
    optional    array<string>    body    采集路径。
    1. 路径必须以/或者字母:\\开头
    2. 不能包含特殊字符<> ' | " 且不能只输入/
    3. 第一级目录不支持通配符*：不能以/**   /*开头
    4.**只能出现一次``
    CCE类型中 容器路径和主机路径必填，标准输出不用
    最小长度：1
    最大长度：128
  --access_config_detail.podNameRegex
    optional    string    body    K8s Pod正则匹配，仅CCE接入类型时使用
  --access_config_detail.repeat_collect
    optional    boolean    body    是否允许此文件重复采集
  --access_config_detail.stderr
    optional    boolean    body    标准输出开关标准错误开关，仅CCE接入类型时使用
  --access_config_detail.stdout
    optional    boolean    body    标准输出开关，仅CCE接入类型时使用
  --access_config_detail.system_fields.[N]
    optional    array<string>    body    系统内置字段：配置日志接入规则时，可以配置系统内置字段，上报日志后，每条日志数据的标签数据中将会有系统字段
    采集场景为主机文件的内置字段为：hostName、hostId、hostIP、pathFile、hostIPv6、category、collectTime、__host_group__
    采集场景为K8S集群容器文件的内置字段为：hostName、hostId、hostIP、pathFile、hostIPv6、clusterId、podName、appName、containerName、nameSpace、category、collectTime、__host_group__、serviceID、podIp、clusterName、workloadType
    若修改时传入此字段，将覆盖原有配置
  --access_config_detail.windows_log_info.categorys.[N]
    optional    array<string>    body    采集Windows事件日志类型。Application：应用系统，System：系统，Security：安全，Setup：启动
  --access_config_detail.windows_log_info.event_level.[N]
    optional    array<string>    body    事件等级。information：info，warning：告警，error：错误，critical：关键，verbose：冗长
  --access_config_detail.windows_log_info.time_offset.offset
    optional    integer    body    偏移时间。
    当"unit"选择"day"时，范围为1~7天。
    当"unit"选择"hour"时，范围为1~168小时。
    当"unit"选择"sec"时，范围为1~604800秒。
  --access_config_detail.windows_log_info.time_offset.unit
    optional    string    body    偏移时间单位。day ：天，hour：小时，sec：秒
  --access_config_tag.[N].key
    optional    string    body    -
  --access_config_tag.[N].value
    optional    string    body    -
  --access_config_type_source
    optional    string    body    日志接入自建软件来源
  --application_id
    optional    string    body    ServiceStage应用ID
  --binary_collect
    optional    boolean    body    二进制采集
  --cluster_id
    optional    string    body    CCE集群ID，当CCE类型时，为必填
  --component_id.[N]
    optional    array<string>    body    ServiceStage组件ID
  --demo_fields.[N].field_name
    optional    string    body    字段名称需和keys中字段保持一致
  --demo_fields.[N].field_value
    optional    string    body    字段值
  --demo_log
    optional    string    body    示例日志
  --disable_labels_prefix
    optional    boolean    body    **参数解释：**
    是否对结构化上报方式中labels字段中非内置字段添加__labels__.前缀的行为进行禁用。
    **约束限制：**
    不涉及。
    **取值范围：**
    - true：禁用，不添加__labels__.前缀。
    - false：不禁用，即添加__labels__.前缀。
    **默认取值：**
    不涉及。
  --encoding_format
    optional    string    body    编码格式，支持UTF-8，GDB默认UTF-8
  --environment_id
    optional    string    body    ServiceStage环境ID
  --host_group_info.host_group_id_list.[N]
    optional    array<string>    body    主机组ID列表
  --incremental_collect
    optional    boolean    body    是否增量采集 true 为是   false为否（全量采集）
  --log_split
    optional    boolean    body    日志拆分
  --processor_type
    optional    string    body    IC结构化解析类型包括 ：SINGLE_LINE 单行全文，MULTI_LINE 多行全文，REGEX 单行正则，MULTI_REGEX 多行正则，SPLIT 分隔符，JSON JSON解析，NGINX nginx解析， COMPOSE组合解析
  --processors.[N].detail.dest_keys.[N]
    optional    array<string>    body    字段重命名替换的字段名称列表
  --processors.[N].detail.drop_keys.[N]
    optional    array<string>    body    删除的字段列表
  --processors.[N].detail.exclude.{*}
    optional    string    body    日志过滤白名单规则 key长度最大为256，value最大长度为128，key不可以重复
  --processors.[N].detail.expand_connector
    optional    string    body    json解析字段名称连接符
  --processors.[N].detail.expand_depth
    optional    integer    body    json解析深度，默认为1层最大4层
  --processors.[N].detail.fields.{*}
    optional    string    body    添加的字段列表：<字段名称 : 字段内容>
  --processors.[N].detail.include.{*}
    optional    string    body    日志过滤白名单规则 key长度最大为256，value最大长度为128，key不可以重复
  --processors.[N].detail.keep_source
    optional    boolean    body    是否上传原始日志
  --processors.[N].detail.keep_source_if_parse_error
    optional    boolean    body    是否上传解析失败日志
  --processors.[N].detail.keys.[N]
    optional    array<string>    body    字段名称列表 与field_name字段保持一致
  --processors.[N].detail.multi_line_regex
    optional    string    body    首行正则表达式
  --processors.[N].detail.regex
    optional    string    body    正则解析正则表达式 单行完全正则，多行完全正则需填此字段
  --processors.[N].detail.set_time
    optional    boolean    body    是否开启自定义时间的开关
  --processors.[N].detail.source_format
    optional    string    body    自定义时间时间格式
  --processors.[N].detail.source_key
    optional    string    body    自定义时间key字段名称
  --processors.[N].detail.source_keys.[N]
    optional    array<string>    body    字段重命名源字段名称列表
  --processors.[N].detail.source_value
    optional    string    body    自定义时间字段value
  --processors.[N].detail.split_sep
    optional    string    body    分隔符 自定义字符最大长度10，自定义字符串最大长度30
  --processors.[N].detail.split_type
    optional    string    body    分隔符类型：char-自定义字符；special_char-不可见字符；string-自定义字符串
  --processors.[N].type
    optional    string    body    解析器类型 processor_regex 正则解析 processor_split_string 分词符 processor_json json解析器类型 processor_gotime自定义时间类型 processor_filter_regex日志过滤 processor_drop删除字段类型 processor_rename修改字段类型
  --recursive_depth
    optional    integer    body    **参数解释：**
    采集路径递归最大深度。
    **取值范围：**
    不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud LTS CreateAccessConfig --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud LTS CreateAccessConfig --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud LTS CreateAccessConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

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
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "LTS.1807",
  "error_msg": "Invalid access config name"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "LTS.0010",
  "error_msg": "The system encountered an internal error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
