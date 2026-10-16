# AcceptScript

功能：审批脚本。
约束条件：只有创建脚本填写了审批人，脚本为待审批状态才能审批。

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`POST /v1/job/scripts/{{script_uuid}}/action`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Language
    optional    string    header    国际化标记，zh-cn表示中文，en-us或不传表示英文。
  --x-project-id
    optional    string    header    项目ID。
  --x-user-profile
    optional    string    header    IAM5.0用户信息。
  --script_uuid
    required    string    path    脚本Uuid
  --status
    required    string    body    审批状态
    APPROVED:审批通过
    REJECTED:审批不通过
  --comments
    optional    string    body    审批意见
```

## 请求示例

1. 执行 `hcloud COC AcceptScript --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud COC AcceptScript --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "comments": "value",
    "status": "value"
  },
  "path": {
    "script_uuid": "value"
  }
}
```

```bash
hcloud COC AcceptScript --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data
    boolean    审批结果
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": true
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
