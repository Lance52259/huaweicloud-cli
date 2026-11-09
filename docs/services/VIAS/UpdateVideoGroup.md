# UpdateVideoGroup

更新视频源分组

- 云服务：VIAS（VIAS）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/video-group/{{video_group_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --video_group_id
    required    string    path    已创建成功的视频源分组id。只能由小写英文字母(a~z)、数字(0~9)、中划线(-)、下划线(\_)组成长度范围是[4,36]
  --video_source_ids.[N]
    required    array<string>    body    分组中的视频源id集。id个数需在1~50，每个id只能由小写英文字母(a~z,)、数字(0~9)、中划线(-)、下划线(\_)组成长度范围为[4, 36]
  --description
    optional    string    body    描述。如不传入则不修改描述。
  --video_group_name
    optional    string    body    视频源分组名称。如不传入则不修改名称，传入则只能由中文、中划线(-)、下划线(\_)、英文字母(a~z)、数字(0~9)组成长度范围为[1, 20]
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud VIAS UpdateVideoGroup --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VIAS UpdateVideoGroup --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "description": "string",
    "video_group_name": "string",
    "video_source_ids": [
      {}
    ]
  },
  "path": {
    "project_id": "value",
    "video_group_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud VIAS UpdateVideoGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
