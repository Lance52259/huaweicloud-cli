# ImportMqsInstanceTopic

导入Topic。

- 云服务：ROMA（ROMA）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/mqs/instances/{{instance_id}}/topics/import`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID。
  --mode
    optional    string    query    导入topic的模式。
    - AddNew：全量新增导入。
    - Merge：合并导入。
    
    默认为AddNew模式。
  --prefix
    optional    string    query    App应用的前缀。
    
    若加上前缀，导入Topic时会拼接前缀和已有的App应用，形成新的App应用名称，再根据新的App应用名称导入Topic。
  --upload_file_name
    required    file    formData    待导入的topic列表文件。
```

## 请求示例

1. 执行 `hcloud ROMA ImportMqsInstanceTopic --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ROMA ImportMqsInstanceTopic --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "formData": {
    "upload_file_name": "path/to/file"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "mode": "value",
    "prefix": "value"
  }
}
```

```bash
hcloud ROMA ImportMqsInstanceTopic --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
