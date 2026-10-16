# ExportUserLoginInfoNew

该接口用于导出连接记录，待废弃。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/connections/desktops/export`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --computer_name
    optional    string    query    计算机名（操作系统信息中可见）。
  --end_time
    optional    string    query    查询的终止时间。指定该参数后，返回的结果为此时间之前的所有登录记录。时间格式如：“2016-08-20T21:11Z”。起始时间不为空时，终止时间为必填参数。
  --language
    optional    string    query    导出语言，默认英文。
    - zh_CN：中文
    - en_US：英文
  --start_time
    optional    string    query    查询的起始时间。指定该参数后，返回的结果为此时间之后的所有登录记录。时间格式如：“2016-08-20T21:11Z”。终止时间不为空时，起始时间为必填参数。
  --terminal_type
    optional    string    query    登录桌面的终端系统类型。
  --user_name
    optional    string    query    登录桌面的用户名。
```

## 请求示例

1. 执行 `hcloud Workspace ExportUserLoginInfoNew --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace ExportUserLoginInfoNew --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "computer_name": "value",
    "end_time": "value",
    "language": "value",
    "start_time": "value",
    "terminal_type": "value",
    "user_name": "value"
  }
}
```

```bash
hcloud Workspace ExportUserLoginInfoNew --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
