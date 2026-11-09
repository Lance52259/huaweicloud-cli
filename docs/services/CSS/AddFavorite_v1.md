# AddFavorite

该接口用于添加到自定义模板。

- 云服务：CSS（CSS）
- 接口版本：v1
- 请求方式：`POST /v1.0/{{project_id}}/clusters/{{cluster_id}}/lgsconf/favorite`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    指定添加自定义模板的集群ID。
  --name
    required    string    body    配置文件名称。4～32个字符，只能包含数字、字母、中划线和下划线，且必须以字母开头。
  --template.templateName
    required    string    body    模板名称。
  --template.desc
    optional    string    body    模板描述。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CSS AddFavorite/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CSS AddFavorite/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "name": "conf1",
    "template": {
      "desc": "自定义模板",
      "templateName": "template1"
    }
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CSS AddFavorite/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
