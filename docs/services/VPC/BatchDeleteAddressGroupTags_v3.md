# BatchDeleteAddressGroupTags

为指定的IP地址组资源实例批量删除标签。
此接口为幂等接口：删除时，如果删除的标签不存在，默认处理成功；删除时不对标签字符集范围做校验。删除时tags结构体不能缺失，key不能为空，或者空字符串。

- 云服务：VPC（VPC）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/address-groups/{{address_group_id}}/tags/delete`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --address_group_id
    required    string    path    功能说明：IP地址组唯一标识
    取值范围：合法UUID
    约束：ID对应的IP地址组必须存在
  --tags.[N].key
    required    string    body    功能说明：标签键
    约束：同一资源的key值不能重复。
  --sys_tags.[N].key
    optional    string    body    功能说明：标签键
    约束：同一资源的key值不能重复。
  --sys_tags.[N].value
    optional    string    body    功能说明：标签值
  --tags.[N].value
    optional    string    body    功能说明：标签值
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud VPC BatchDeleteAddressGroupTags/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VPC BatchDeleteAddressGroupTags/v3 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "sys_tags": [
      {
        "key": "string",
        "value": "string"
      }
    ],
    "tags": [
      {
        "key": "string",
        "value": "string"
      }
    ]
  },
  "path": {
    "address_group_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud VPC BatchDeleteAddressGroupTags/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
