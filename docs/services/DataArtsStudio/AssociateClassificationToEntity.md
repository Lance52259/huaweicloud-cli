# AssociateClassificationToEntity

将一个分类关联到一个或多个指定guid的资产上

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`POST /v3/{{project_id}}/asset/entities/guid/{{guid}}/classification`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    required    string    header    DataArts Studio工作空间ID
  --guid
    required    string    path    资产标识guid
  --name
    required    string    body    分类名称
  --create_time
    optional    number    body    分类创建时间
  --create_user
    optional    string    body    分类创建者
  --description
    optional    string    body    分类描述
  --guid
    optional    string    body    分类的guid标志
  --update_time
    optional    number    body    分类更新时间
  --update_user
    optional    string    body    分类更新者
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DataArtsStudio AssociateClassificationToEntity --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio AssociateClassificationToEntity --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "create_time": 0,
    "create_user": "string",
    "description": "string",
    "guid": "string",
    "name": "string",
    "update_time": 0,
    "update_user": "string"
  },
  "path": {
    "guid": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DataArtsStudio AssociateClassificationToEntity --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
