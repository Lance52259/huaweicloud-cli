# BatchCreateVolumeTags

为指定云硬盘批量添加标签。

添加标签时，如果云硬盘的标签已存在相同key，则会覆盖已有标签。
单个云硬盘最多支持创建10个标签。

- 云服务：EVS（EVS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/cloudvolumes/{{volume_id}}/tags/action`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --volume_id
    required    string    path    云硬盘ID。
  --action
    required    string    body    操作标识，当前支持的取值如下：
    
    添加标签：create
  --tags.[N].key
    required    string    body    标签键。同一资源的key值不能重复。
    最大长度36个字符。
    字符集：A-Z，a-z ， 0-9，‘-’，‘_’，UNICODE字符（\u4E00-\u9FFF）。
  --tags.[N].value
    required    string    body    标签值。
    最大长度43个字符。
    字符集：A-Z，a-z ， 0-9，‘.’，‘-’，‘_’，UNICODE字符（\u4E00-\u9FFF）。
```

## 请求示例

1. 执行 `hcloud EVS BatchCreateVolumeTags --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EVS BatchCreateVolumeTags --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "action": "value",
    "tags": [
      {
        "key": "value",
        "value": "value"
      }
    ]
  },
  "path": {
    "project_id": "value",
    "volume_id": "value"
  }
}
```

```bash
hcloud EVS BatchCreateVolumeTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 错误响应示例（HTTP 400）

```json
{
  "error": {
    "code": "XXX",
    "message": "XXXX"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
