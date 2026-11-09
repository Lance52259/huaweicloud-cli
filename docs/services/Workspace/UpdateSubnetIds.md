# UpdateSubnetIds

用于修改站点业务子网。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/sites/{{site_id}}/subnet-ids`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --site_id
    required    string    path    站点ID。
  --subnet_ids.[N]
    optional    array<string>    body    业务子网id。
  --vpc_config_infos.[N].default_access_vpc
    optional    boolean    body    是否为默认接入VPC。
  --vpc_config_infos.[N].subnet_ids.[N]
    optional    array<string>    body    子网ID列表。
  --vpc_config_infos.[N].used_subnet_ids.[N]
    optional    array<string>    body    已使用的子网信息。
  --vpc_config_infos.[N].vpc_id
    optional    string    body    VPC ID。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Workspace UpdateSubnetIds --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace UpdateSubnetIds --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "subnet_ids": [
      {}
    ],
    "vpc_config_infos": [
      {
        "default_access_vpc": true,
        "subnet_ids": [
          {}
        ],
        "used_subnet_ids": [
          {}
        ],
        "vpc_id": "string"
      }
    ]
  },
  "path": {
    "project_id": "value",
    "site_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Workspace UpdateSubnetIds --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    任务id。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
