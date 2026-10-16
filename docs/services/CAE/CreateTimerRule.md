# CreateTimerRule

创建定时启停规则。

- 云服务：CAE（CAE）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/cae/timer-rules`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Environment-ID
    required    string    header    环境ID。     
    - 获取环境ID，通过《[云应用引擎API参考](https://support.huaweicloud.com/api-cae/ListEnvironments.html)》的“获取环境列表”章节获取环境信息。    
    - 请求响应成功后在响应体的items数组中的一个元素即为一个环境的信息，其中id字段即是环境ID。
  --X-Enterprise-Project-ID
    optional    string    header    企业项目ID。 
    - 创建环境时，环境会绑定企业项目ID。     
    - 最大长度36字节，带“-”连字符的UUID格式，或者是字符串“0”。    
    - 该字段不传（或传为字符串“0”）时，则查询默认企业项目下的资源。
    
    > 关于企业项目ID的获取及企业项目特性的详细信息，请参见《[企业管理服务用户指南](https://support.huaweicloud.com/usermanual-em/zh-cn_topic_0126101490.html)》。
  --api_version
    optional    string    body    API版本，固定值“v1”，该值不可修改。
  --kind
    optional    string    body    API类型，固定值“TimerRule”，该值不可修改。
  --spec.apps.[N].app_id
    optional    string    body    应用ID。
  --spec.apps.[N].app_name
    optional    string    body    应用名称。
  --spec.components.[N].component_id
    optional    string    body    组件ID。
  --spec.components.[N].component_name
    optional    string    body    组件名称。
  --spec.cron
    optional    string    body    cron表达式。
  --spec.effective_policy
    optional    string    body    定时启停规则的定时类别: onetime/periodic。
  --spec.effective_range
    optional    string    body    定时启停规则生效范围: component/application/environment。
  --spec.name
    optional    string    body    定时启停规则名称。
  --spec.status
    optional    string    body    定时启停规则状态（是否开启）：on/off。
  --spec.type
    optional    string    body    定时启停规则的类型：stop/start。
```

## 请求示例

1. 执行 `hcloud CAE CreateTimerRule --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CAE CreateTimerRule --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "api_version": "value",
    "kind": "value",
    "spec": {
      "apps": [
        {
          "app_id": "value",
          "app_name": "value"
        }
      ],
      "components": [
        {
          "component_id": "value",
          "component_name": "value"
        }
      ],
      "cron": "value",
      "effective_policy": "value",
      "effective_range": "value",
      "name": "value",
      "status": "value",
      "type": "value"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud CAE CreateTimerRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  api_version
    string    API版本，固定值“v1”，该值不可修改。
  kind
    string    API类型，固定值“TimerRule”，该值不可修改。
  items.[N].id
    string    定时启停规则ID，在创建定时启停规则时会忽略。
  items.[N].name
    string    定时启停规则名称。
  items.[N].type
    string    定时启停规则的类型：stop/start。
  items.[N].status
    string    定时启停规则状态（是否开启）：on/off。
  items.[N].env_id
    string    环境ID。
  items.[N].apps.[N].app_id
    string    应用ID。
  items.[N].apps.[N].app_name
    string    应用名称。
  items.[N].components.[N].component_id
    string    组件ID。
  items.[N].components.[N].component_name
    string    组件名称。
  items.[N].component_number
    integer    定时启停规则包含的组件个数，在创建定时启停规则时会忽略。
  items.[N].cron
    string    cron表达式。
  items.[N].effective_range
    string    定时启停规则生效范围: component/application/environment。
  items.[N].effective_policy
    string    定时启停规则的定时类别: onetime/periodic。
  items.[N].last_execution_status
    string    上次执行的状态：abnormal/normal/executing，在创建定时启停规则时会忽略。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n  \"api_version\": \"v1\",\n  \"kind\": \"TimerRule\",\n  \"items\": [\n    {\n      \"id\": \"string\",\n      \"name\": \"string\",\n      \"type\": \"start\",\n      \"env_id\": \"string\",\n      \"cron\": \"0 16 17 31 1 ? 2023\",\n      \"component_number\": 2,\n      \"status\": \"off\",\n      \"last_execution_status\": \"normal\",\n      \"effective_range\": \"application\",\n      \"effective_policy\": \"onetime\",\n      \"apps\": [\n        {\n          \"app_id\": \"string\",\n          \"app_name\": \"string\"\n        }\n      ]\n  ]\n}"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
