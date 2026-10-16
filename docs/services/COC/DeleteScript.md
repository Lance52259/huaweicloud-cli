# DeleteScript

删除作业脚本：自定义脚本。

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`DELETE /v1/job/scripts/{{script_uuid}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Language
    optional    string    header    国际化标记，zh-cn表示中文，en-us或不传表示英文
  --x-project-id
    optional    string    header    项目ID，一个项目对应一个region
  --x-user-profile
    optional    string    header    IAM5.0用户信息
  --script_uuid
    required    string    path    脚本uuid
```

## 请求示例

1. 执行 `hcloud COC DeleteScript --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud COC DeleteScript --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "script_uuid": "value"
  }
}
```

```bash
hcloud COC DeleteScript --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data
    string    被删除脚本的uuid
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": "SC2023102521413701c4a8a62"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "COC.00040701",
  "error_msg": "error_msg"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
