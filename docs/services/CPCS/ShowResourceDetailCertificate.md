# ShowResourceDetailCertificate

获取所监控或者统计的证书详情。

- 云服务：CPCS（CPCS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/dew/cpcs/resource/certificates`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --algorithm_type
    optional    string    query    算法类型，默认空字符串，0：国密，1：国际
  --app_id
    optional    string    query    应用id，默认空字符串，默认查询所有的应用
  --certificate_type
    optional    string    query    证书类型，默认空字符串，0：根证书，1：业务证书
  --cluster_id
    optional    string    query    集群id，默认空字符串，默认查询所有集群
  --from
    optional    integer    query    查询起始时间戳，毫秒级时间戳，默认为0，默认从三天前查询
  --limit
    optional    integer    query    页面大小，不超过1500
  --offset
    optional    integer    query    页数，默认1
  --service_type
    optional    string    query    密码服务类型，默认空字符串，默认查询所有密码服务类型
  --to
    optional    integer    query    查询终止时间戳，毫秒级时间戳，默认为0，默认查询到当前时间
```

## 请求示例

1. 执行 `hcloud CPCS ShowResourceDetailCertificate --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CPCS ShowResourceDetailCertificate --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "algorithm_type": "value",
    "app_id": "value",
    "certificate_type": "value",
    "cluster_id": "value",
    "from": 1,
    "limit": 1,
    "offset": 1,
    "service_type": "value",
    "to": 1
  }
}
```

```bash
hcloud CPCS ShowResourceDetailCertificate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  metric_name
    string    资源名称
  certificate_list.[N].name
    string    证书名称
  certificate_list.[N].id
    string    证书ID
  certificate_list.[N].tenant_id
    string    租户ID
  certificate_list.[N].cluster_id
    string    集群ID
  certificate_list.[N].server_type
    string    密码服务类型
  certificate_list.[N].certificate_type
    string    证书类型，0：根证书，1：业务证书
  certificate_list.[N].algorithm_type
    string    算法类型，0：国密，1：国际
  certificate_list.[N].algorithm
    string    算法名称
  certificate_list.[N].start_time
    integer    开始时间，UNIX时间戳，单位毫秒
  certificate_list.[N].expired_time
    integer    过期时间，UNIX时间戳，单位毫秒
  certificate_list.[N].issuer
    string    签发者
  certificate_list.[N].user
    string    用户
  certificate_list.[N].status
    integer    证书状态，0：正常，2：过期，3：即将过期
  certificate_list.[N].create_time
    string    创建时间
  total_count
    integer    证书总数
  expired_count
    integer    证书过期数量
  expiring_count
    integer    证书即将过期数量
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "certificate_list": [
    {
      "algorithm": "RSA",
      "algorithm_type": null,
      "certificate_type": "0",
      "cluster_id": "227c92f3b5e849e3bbff50f1b57c2143",
      "create_time": "2024-05-28 13:53:50",
      "expired_time": 2370492940000,
      "id": "216e49989f583aacf829d4dbce584c76",
      "issuer": "",
      "name": "缺省RSA证书_0",
      "server_type": "SSL_VPN",
      "start_time": 1739772940000,
      "status": 0,
      "tenant_id": "3bab8e245e854f68af5967c00dd43127",
      "user": ""
    },
    {
      "algorithm": "SM2",
      "algorithm_type": null,
      "certificate_type": "0",
      "cluster_id": "227c92f3b5e849e3bbff50f1b57c2143",
      "create_time": "2024-05-28 13:53:50",
      "expired_time": 2370492940000,
      "id": "83da123629dc87ca10a19251a24407dc",
      "issuer": "",
      "name": "缺省SM2证书_0",
      "server_type": "SSL_VPN",
      "start_time": 1739772940000,
      "status": 0,
      "tenant_id": "3bab8e245e854f68af5967c00dd43127",
      "user": ""
    }
  ],
  "expired_count": 0,
  "expiring_count": 0,
  "metric_name": "证书的详情信息",
  "total_count": 8
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
