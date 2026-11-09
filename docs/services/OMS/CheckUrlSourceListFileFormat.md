# CheckUrlSourceListFileFormat

检查url来源列表文件格式是否有效

- 云服务：OMS（OMS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/objectstorage/buckets/url-source-list-file`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --ak
    required    string    body    目的端桶的AK（最大长度100个字符）。
  --list_file_key
    required    string    body    对象列表文件或URL列表文件对象名。
  --obs_bucket
    required    string    body    存放对象列表文件的OBS桶名。
    请确保与目的端桶处于同一区域，否则将导致任务创建失败。
  --region
    required    string    body    桶所处的区域。
  --sk
    required    string    body    目的端桶的SK（最大长度100个字符）。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud OMS CheckUrlSourceListFileFormat --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud OMS CheckUrlSourceListFileFormat --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "ak": "9NV6VOXXX...",
    "list_file_key": "object_list_file.txt",
    "obs_bucket": "a",
    "region": "cn-north-1",
    "sk": "HTqVahv2cBXXXXXX..."
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud OMS CheckUrlSourceListFileFormat --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
