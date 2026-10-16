# DeleteCIInstance

批量删除实例数据

- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`DELETE /rest/tenant-resource/v1/instances/batch/{{class-name}}/{{path-id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --class-name
    required    string    path    资源类型
  --path-id.[N]
    required    array<string>    path    路径Id
  --deleteRelation
    optional    boolean    query    是否删除关系
```

## 请求示例

1. 执行 `hcloud ManageOneOCHCS DeleteCIInstance --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneOCHCS DeleteCIInstance --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "class-name": "value",
    "path-id.[N]": [
      "value1"
    ]
  },
  "query": {
    "deleteRelation": true
  }
}
```

```bash
hcloud ManageOneOCHCS DeleteCIInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{}
```

## 常见错误码

该云服务暂无内置错误码数据。
