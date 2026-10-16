# ListProjectStrategy

获取策略列表

- 云服务：CodeArtsPipeline（CodeArtsPipeline）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/rule-sets/query`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --include_tenant_rule_set
    required    boolean    query    是否包含租户级规则
  --limit
    required    integer    query    每页显示的条目数量
  --offset
    required    integer    query    偏移量，表示从此偏移量开始查询，offset大于等于0
  --is_valid
    optional    boolean    query    是否有效
  --name
    optional    string    query    策略名称，用于模糊查询
  --type
    optional    string    query    策略类型
```

## 请求示例

1. 执行 `hcloud CodeArtsPipeline ListProjectStrategy --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsPipeline ListProjectStrategy --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "include_tenant_rule_set": true,
    "is_valid": true,
    "limit": 1,
    "name": "value",
    "offset": 1,
    "type": "value"
  }
}
```

```bash
hcloud CodeArtsPipeline ListProjectStrategy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": [
    {
      "id": "98183e0e70634f4d99da7dc549496652",
      "is_public": false,
      "is_valid": true,
      "level": "project",
      "name": "创建策略-20230915203425",
      "operate_time": 1694781278000,
      "operator": "devcloud_xxx",
      "version": "82ed35e3ecd041ebace8d62347042368"
    },
    {
      "id": "becbd00aa13147c6a226283a4bad57e0",
      "is_public": false,
      "is_valid": true,
      "level": "project",
      "name": "创建策略-20230817183223",
      "operate_time": 1693900336000,
      "operator": "devcloud_xxx",
      "version": "e3cc0a3df511486ea36bdcb46df724f8"
    },
    {
      "id": "52b24f9add844832a2af11f2e760c730",
      "is_public": false,
      "is_valid": true,
      "level": "project",
      "name": "codecheck-copy",
      "operate_time": 1693900325000,
      "operator": "devcloud_xxx",
      "version": "a2e50e1972f348e0838679eabe0b4467"
    },
    {
      "id": "d899845c2eff4fa18860fa4b31c5ee31",
      "is_public": false,
      "is_valid": true,
      "level": "project",
      "name": "codecheck",
      "operate_time": 1693300726000,
      "operator": "devcloud_xxx",
      "version": "20f79c6ff8844f5391882d7b3497761b"
    }
  ],
  "total": 4
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DEVCP.00000001",
  "error_msg": "The format of message is error"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "DEVCP.00000001",
  "error_msg": "The format of message is error"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "DEVCP.00000001",
  "error_msg": "The format of message is error"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "DEVCP.00000001",
  "error_msg": "The format of message is error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
