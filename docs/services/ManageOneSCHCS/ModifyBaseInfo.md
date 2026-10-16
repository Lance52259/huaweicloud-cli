# ModifyBaseInfo

弹性云服务器更新名称，描述等信息。

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`PUT /rest/orchestration/v3.0/fcecs/servers/{{server_id}}/base-info`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --region
    required    string    header    区域。
  --X-Language
    optional    string    header    语言信息。
  --server_id
    required    string    path    弹性云服务器ID。
  --cloud_infra_id
    optional    string    body    云资源池ID。
  --description
    optional    string    body    弹性云服务器描述。不能输入“>”和“<”。长度范围是0到255个字节，中文占三个字节。名称与描述不能同时为空。
  --name
    optional    string    body    弹性云服务器名称。只能由中文、英文字母、数字、中划线、下划线、空格组成。长度范围是1到64位。名称与描述不能同时为空。
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS ModifyBaseInfo --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ModifyBaseInfo --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "cloud_infra_id": "value",
    "description": "value",
    "name": "value"
  },
  "path": {
    "server_id": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS ModifyBaseInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "task_id": "95as5bccd-163c-418d-897d-478d3b86asd36"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
