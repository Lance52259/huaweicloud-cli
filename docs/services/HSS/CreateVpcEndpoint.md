# CreateVpcEndpoint

创建VPC终端节点。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`POST /v5/{{project_id}}/host-management/vpc-endpointes`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --host_id_list.[N]
    optional    array<string>    body    **参数解释**
    主机id列表
    **约束限制**:
    不涉及
    **取值范围**
    字符长度1-256位
    **默认取值**:
    不涉及
  --vpc_list.[N].subnet_id_list.[N]
    optional    array<string>    body    子网id
  --vpc_list.[N].vpc_id
    optional    string    body    **参数解释**
    Vpc标识ID
    **约束限制**:
    不涉及
    **取值范围**
    字符长度1-256位
    **默认取值**:
    不涉及
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud HSS CreateVpcEndpoint --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS CreateVpcEndpoint --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "host_id_list": [
      {}
    ],
    "vpc_list": [
      {
        "subnet_id_list": [
          {}
        ],
        "vpc_id": "value"
      }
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
hcloud HSS CreateVpcEndpoint --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
