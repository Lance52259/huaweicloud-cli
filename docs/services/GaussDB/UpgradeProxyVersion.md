# UpgradeProxyVersion

升级数据库代理实例内核版本。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/proxy/{{proxy_id}}/upgrade-version`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型。默认en-us。
    取值范围：
    - en-us
    - zh-cn
  --instance_id
    required    string    path    实例ID，严格匹配UUID规则。
  --proxy_id
    required    string    path    数据库代理ID，严格匹配UUID规则。
  --source_version
    required    string    body    升级前源内核版本号
  --target_version
    required    string    body    目标升级内核版本号
```

## 请求示例

1. 执行 `hcloud GaussDB UpgradeProxyVersion --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB UpgradeProxyVersion --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "source_version": "value",
    "target_version": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value",
    "proxy_id": "value"
  }
}
```

```bash
hcloud GaussDB UpgradeProxyVersion --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  update_result.[N].instance_id
    string    实例id.
  update_result.[N].workflow_id
    string    工作流Id。
  update_result.[N].state
    string    agent返回的升级下发状态码，默认返回。
  update_result.[N].error_message
    string    错误消息。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "update_result": [
    {
      "error_message": null,
      "state": "ACCEPT",
      "workflow_id": "375ac6a4-2788-4e45-83bf-8a9d2324317f"
    },
    {
      "error_message": "Upgrade failed due to insufficient subnet ip",
      "state": "REJECT",
      "workflow_id": "375ac6a4-2788-4e45-83be-8a9d2324327f"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
