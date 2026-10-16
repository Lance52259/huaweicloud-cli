# UpdateEntityAttribute

修改资产指定属性。

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`PUT /v3/{{project_id}}/asset/guid/{{guid}}/attribute`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    required    string    header    工作空间ID，获取方法请参见[实例ID和工作空间ID](dataartsstudio_02_0350.xml)。
  --guid
    required    string    path    资产guid，获取方法请参见[数据资产guid](dataartsstudio_02_0351.xml)。
  --attr_name
    required    string    query    要修改的属性名称，如description、alias、comment等。
  --attr_value
    required    string    query    要修改的属性值。
```

## 请求示例

1. 执行 `hcloud DataArtsStudio UpdateEntityAttribute --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio UpdateEntityAttribute --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "guid": "value",
    "project_id": "value"
  },
  "query": {
    "attr_name": "value",
    "attr_value": "value"
  }
}
```

```bash
hcloud DataArtsStudio UpdateEntityAttribute --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
