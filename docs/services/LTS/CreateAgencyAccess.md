# CreateAgencyAccess

新建跨账号日志接入

- 云服务：LTS（LTS）
- 接口版本：v2
- 请求方式：`POST /v2.0/{{project_id}}/lts/createAgencyAccess`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --preview_agency_list.[N].agency_access_type
    required    string    body    日志访问类型
  --preview_agency_list.[N].agency_domain_name
    required    string    body    委托账号名称
  --preview_agency_list.[N].agency_log_access
    required    string    body    跨账号日志接入配置名称
  --preview_agency_list.[N].agency_name
    required    string    body    委托名称
  --preview_agency_list.[N].agency_project_id
    required    string    body    委托项目id
  --preview_agency_list.[N].be_agency_project_id
    required    string    body    被委托项目id
  --preview_agency_list.[N].log_agencyGroup_id
    required    string    body    委托日志组id
  --preview_agency_list.[N].log_agencyGroup_name
    required    string    body    委托日志组名称
  --preview_agency_list.[N].log_agencyStream_id
    required    string    body    委托日志流id
  --preview_agency_list.[N].log_agencyStream_name
    required    string    body    委托日志流名称
  --preview_agency_list.[N].log_beAgencygroup_id
    required    string    body    被委托日志组id
  --preview_agency_list.[N].log_beAgencygroup_name
    required    string    body    被委托日志组名称
  --preview_agency_list.[N].log_beAgencystream_id
    required    string    body    被委托日志流id
  --preview_agency_list.[N].log_beAgencystream_name
    required    string    body    被委托日志流名称
  --preview_agency_list.[N].agency_accessConfig_id
    optional    string    body    跨账号日志接入配置id
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud LTS CreateAgencyAccess --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud LTS CreateAgencyAccess --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud LTS CreateAgencyAccess --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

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
### 错误响应示例（HTTP 400）

```json
{
  "message": {
    "code": "LTS.0420",
    "details": "Agency not existed, check domain name and agency name"
  }
}
```
### 错误响应示例（HTTP 500）

```json
{
  "message": {
    "code": "LTS.0010",
    "details": "The system encountered an internal error"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
