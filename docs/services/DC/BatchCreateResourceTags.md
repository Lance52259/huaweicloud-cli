# BatchCreateResourceTags

- 为指定实例批量添加或删除标签
- 标签管理服务需要使用该接口批量管理实例的标签。
- 一个资源上最多有10个标签。

- 云服务：DC（DC）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/{{resource_type}}/{{resource_id}}/tags/action`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --resource_id
    required    string    path    资源实例ID
  --resource_type
    required    string    path    - 专线服务资源类型，包括dc-directconnect/dc-vgw/dc-vif
    - dc-directconnect: 专线物理连接
    - dc-vgw： 虚拟网关
    - dc-vif： 虚拟接口
  --action
    required    string    body    功能说明：操作标识。
    取值范围：
    create（创建）
    delete（删除）
  --sys_tags.[N].key
    optional    string    body    标签键，取值可以包含任意语种字母、数字、空格，以及_.:=+-@特殊字符，但首尾不能含有空格，不能以_sys_开头。
  --sys_tags.[N].value
    optional    string    body    标签值，格式为取值可以包含任意语种字母、数字、空格，以及_.:/=+-@特殊字符。
  --tags.[N].key
    optional    string    body    标签键，取值可以包含任意语种字母、数字、空格，以及_.:=+-@特殊字符，但首尾不能含有空格，不能以_sys_开头。
  --tags.[N].value
    optional    string    body    标签值，格式为取值可以包含任意语种字母、数字、空格，以及_.:/=+-@特殊字符。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DC BatchCreateResourceTags --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DC BatchCreateResourceTags --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "action": "value",
    "sys_tags": [
      {
        "key": "value",
        "value": "value"
      }
    ],
    "tags": [
      {
        "key": "value",
        "value": "value"
      }
    ]
  },
  "path": {
    "project_id": "value",
    "resource_id": "value",
    "resource_type": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DC BatchCreateResourceTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
