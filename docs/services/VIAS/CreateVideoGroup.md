# CreateVideoGroup

创建视频源分组

- 云服务：VIAS（VIAS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/video-group`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --access_type
    required    string    body    接入方式，只能选择cloud 或者 edge
  --video_group_name
    required    string    body    视频源分组名称，只能由中文、小写英文字母(a~z)、大写英文字母(A~Z)、数字(0~9)组成, 长度范围为[1, 20]
  --description
    optional    string    body    视频源分组描述
  --video_source_ids.[N]
    optional    array<string>    body    选中分组内视频源id列表，只能由小写英文字母(a~z,)、数字(0~9)、中划线(-)、下划线(\_)组成, 长度范围为[4, 36]
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud VIAS CreateVideoGroup --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VIAS CreateVideoGroup --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "access_type": "string",
    "description": "string",
    "video_group_name": "string",
    "video_source_ids": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud VIAS CreateVideoGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  video_group_id
    string    视频源分组id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "video_group_id": "a9334780-a53c-454e-a3c1-259c54678ec1"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
