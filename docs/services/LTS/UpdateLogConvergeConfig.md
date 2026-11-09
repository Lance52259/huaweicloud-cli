# UpdateLogConvergeConfig

只能由管理员或者委托管理员 ,更新汇聚配置

- 云服务：LTS（LTS）
- 接口版本：v2
- 请求方式：`PUT /v1/{{project_id}}/lts/log-converge-config`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --management_account_id
    required    string    body    管理员或者委托管理员账号id
  --management_project_id
    required    string    body    管理员或者委托管理员项目id
  --member_account_id
    required    string    body    组织成员账号id
  --organization_id
    required    string    body    组织id
  --create_time
    optional    integer    body    创建时间
  --id
    optional    string    body    ID
  --log_mapping_config.[N].log_stream_config.[N].source_log_stream_id
    optional    string    body    源日志流ID
  --log_mapping_config.[N].log_stream_config.[N].target_log_stream_eps_id
    optional    string    body    目标日志流EPS ID
  --log_mapping_config.[N].log_stream_config.[N].target_log_stream_id
    optional    string    body    目标日志流ID
  --log_mapping_config.[N].log_stream_config.[N].target_log_stream_name
    optional    string    body    目标日志流名称
  --log_mapping_config.[N].log_stream_config.[N].target_log_stream_ttl
    optional    integer    body    目标日志流ttl
  --log_mapping_config.[N].source_log_group_id
    optional    string    body    源日志组ID
  --log_mapping_config.[N].target_log_group_id
    optional    string    body    目标日志组ID
  --log_mapping_config.[N].target_log_group_name
    optional    string    body    目标日志组名称
  --member_project_id
    optional    string    body    组织成员项目id
  --status
    optional    string    body    状态
  --update_time
    optional    integer    body    更新时间
  --version
    optional    string    body    版本
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud LTS UpdateLogConvergeConfig --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud LTS UpdateLogConvergeConfig --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "create_time": 1,
    "id": "value",
    "log_mapping_config": [
      {
        "log_stream_config": [
          {
            "source_log_stream_id": "value",
            "target_log_stream_eps_id": "value",
            "target_log_stream_id": "value",
            "target_log_stream_name": "value",
            "target_log_stream_ttl": 1
          }
        ],
        "source_log_group_id": "value",
        "target_log_group_id": "value",
        "target_log_group_name": "value"
      }
    ],
    "management_account_id": "37171f0867224cd59ecbeeb7deb8478c",
    "management_project_id": "39f98c6849d94b9285e5d75052d60b74",
    "member_account_id": "72a6744a41a848ed8bd045a7b6dedc78",
    "member_project_id": "value",
    "organization_id": "o-bibl3pen3vuazdnnj6tdyirnzs3n9bs4",
    "status": "value",
    "update_time": 1,
    "version": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud LTS UpdateLogConvergeConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "status": "creating"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
