# CreateFavorite

添加收藏。

- 云服务：eiHealth（eiHealth）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/eihealth-projects/{{eihealth_project_id}}/favorites`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --eihealth_project_id
    required    string    path    平台项目ID，您可以在平台单击所需的项目名称，进入项目设置页面查看。
  --display_info
    required    string    body    展示信息。
  --location_info
    required    string    body    定位信息。
  --resource_id
    required    string    body    收藏的资源ID。
  --resource_name
    required    string    body    收藏的资源名称，正则匹配中文，英文字母和数字及下划线。
  --resource_type
    required    string    body    收藏的资源类型，正则匹配英文字母和数字及下划线。
  --type
    required    string    body    收藏类型。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud eiHealth CreateFavorite/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud eiHealth CreateFavorite/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "display_info": "{\"smiles\":\"c1ccccc1\",\"molecule_name\":\"AA-173/40757587\"}",
    "location_info": "{\"receptor_idx\":\"1\",\"result_idx\":\"1\"}",
    "resource_id": "baabcb56-5bb6-11eb-8a0d-fa163e3ddba1",
    "resource_name": "demo-resource",
    "resource_type": "OPTIMIZATION",
    "type": "MICROMOLECULE"
  },
  "path": {
    "eihealth_project_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud eiHealth CreateFavorite/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  id
    string    收藏记录ID。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "id": "baabcb56-5bb6-11eb-8a0d-fa163e3ddba1"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
