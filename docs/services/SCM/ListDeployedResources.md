# ListDeployedResources

查询证书已部署的具体资源。针对已签发和上传的非国密证书。

- 云服务：SCM（SCM）
- 接口版本：v3
- 请求方式：`POST /v3/scm/deployed-resources`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --certificate_ids.[N]
    required    array<string>    body    证书ID列表。
  --service_names.[N]
    required    array<string>    body    服务名称列表。
    - WAF：查询证书关联Web应用防火墙的资源。
    - CDN：查询证书关联内容分发网络的资源。
    - ELB：查询证书关联弹性负载均衡（经典型）的资源。
    - ALL：查询证书以上四种服务的资源。
```

## 请求示例

1. 执行 `hcloud SCM ListDeployedResources --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SCM ListDeployedResources --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "certificate_ids": [
      {}
    ],
    "service_names": [
      {}
    ]
  }
}
```

```bash
hcloud SCM ListDeployedResources --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  results.[N].certificate_id
    string    证书ID。
  results.[N].total_num
    integer    当前证书在所查询服务中已部署资源总数。
  results.[N].deployed_resources.[N].service
    string    证书已部署资源服务名称。
    - WAF：证书关联Web应用防火墙的资源。
    - CDN：证书关联内容分发网络的资源。
    - ELB：证书关联弹性负载均衡（经典型）的资源。
  results.[N].deployed_resources.[N].resource_num
    integer    证书在当前服务已部署资源数量。
  results.[N].deployed_resources.[N].resource_location
    string    全局服务或Region级服务。
  results.[N].deployed_resources.[N].region_resources.[N].region_id
    string    局点ID。当服务为全局服务时，region_id为global，其余按照IAM的标准命名。
  results.[N].deployed_resources.[N].region_resources.[N].is_error
    boolean    请求当前region资源信息过程中，响应是否存在异常的标志。
    - true : 存在异常，当前region所统计数据不准确
    - false: 无异常，当前region所统计数据准确
  results.[N].deployed_resources.[N].region_resources.[N].resources.[N].resource_id
    string    资源ID。
  results.[N].deployed_resources.[N].region_resources.[N].resources.[N].resource_name
    string    资源名称。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "results": [
    {
      "certificate_id": "scs1665472591541",
      "deployed_resources": [
        {
          "region_resources": [
            {
              "is_error": false,
              "region_id": "cn-north-7",
              "resources": [
                {
                  "resource_id": "d93c9fe40959468eb2baf32590a1140a",
                  "resource_name": "xxxx"
                }
              ]
            }
          ],
          "resource_location": "region",
          "resource_num": 1,
          "service": "ELB"
        }
      ],
      "total_num": 1
    }
  ]
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "SCM.XXX",
  "error_msg": "XXX"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "SCM.XXX",
  "error_msg": "XXX"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "SCM.XXX",
  "error_msg": "XXX"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
