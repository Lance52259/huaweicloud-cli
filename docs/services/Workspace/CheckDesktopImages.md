# CheckDesktopImages

用于校验指定桌面列表的桌面镜像，当前是否存在，如果存在返回对应的imageId，不存在就不返回。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/desktops/check-images`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --desktop_ids.[N]
    optional    array<string>    body    操作的桌面ID列表。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Workspace CheckDesktopImages --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace CheckDesktopImages --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "desktop_ids": [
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
hcloud Workspace CheckDesktopImages --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  image_infos.[N].desktop_id
    string    桌面id。
  image_infos.[N].image_id
    string    镜像ID。
  image_infos.[N].image_name
    string    镜像名称。
  image_infos.[N].image_type
    string    镜像类型。
  image_infos.[N].os_type
    string    镜像系统类型。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "image_infos": [
    {
      "desktop_id": "0730042a-b9c7-4279-bb24-d3fd299a2efe",
      "image_id": "b669106a-1395-4f24-92af-d884c227e558",
      "image_type": "market",
      "os_type": "Windows"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
