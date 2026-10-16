# CreateResourceConfig

创建云日志资源

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/workspaces/{{workspace_id}}/siem/cloud-logs/resource`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace_id
    required    string    path    工作空间ID
  --domain_id
    required    string    body    租户ID
  --resources.[N].enable
    required    string    body    是否使能： active, inactive
  --resources.[N].region_id
    required    string    body    区域ID
```

## 请求示例

1. 执行 `hcloud SecMaster CreateResourceConfig/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster CreateResourceConfig/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "domain_id": "value",
    "resources": [
      {
        "enable": "value",
        "region_id": "value"
      }
    ]
  },
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

```bash
hcloud SecMaster CreateResourceConfig/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  datasets.[N].alert
    boolean    是否触发告警
  datasets.[N].allow_alert
    boolean    是否允许告警
  datasets.[N].allow_lts
    boolean    是否允许长期存储
  datasets.[N].create_time
    integer    创建时间，单位为毫秒的时间戳
  datasets.[N].domain_id
    string    租户ID，唯一标识
  datasets.[N].enable
    string    启用状态，例如 "active" 表示启用
  datasets.[N].project_id
    string    项目ID，唯一标识
  datasets.[N].region
    boolean    是否是区域级数据
  datasets.[N].region_id
    string    区域ID，表示当前区域
  datasets.[N].success
    boolean    操作是否成功
  datasets.[N].total
    integer    总记录数
  datasets.[N].update_time
    integer    更新时间，单位为毫秒的时间戳
  datasets.[N].workspace_id
    string    工作空间ID，唯一标识
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
