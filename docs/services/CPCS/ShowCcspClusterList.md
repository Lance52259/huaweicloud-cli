# ShowCcspClusterList

查询密码服务集群列表

- 云服务：CPCS（CPCS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/dew/cpcs/cluster`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    指定查询返回记录条数，默认值10
  --name
    optional    string    query    集群名称
  --offset
    optional    integer    query    索引位置，从offset指定的下一条数据开始查询默认值为0
  --service_type
    optional    string    query    集群所属的服务类型：
    - **ENCRYPT_DECRYPT** : 加解密服务；
    - **SIGN_VERIFY** : 签名验签服务；
    - **KMS** : 密钥管理服务；
    - **TIMESTAMP** : 时间戳服务；
    - **COLLA_SIGN** : 协同签名服务；
    - **OTP** : 动态令牌服务；
    - **DB_ENCRYPT** : 数据库加密服务；
    - **FILE_ENCRYPT** : 文件加密服务
    - **TIMESTAMP** : 时间戳服务；
    - **DIGIT_SEAL** : 电子签章服务；
    - **SSL_VPN** : ssl vpn服务；
  --sort_dir
    optional    string    query    排序方向，支持以下值：
    - **DESC** : 降序（默认）
    - **ASC** : 升序
  --sort_key
    optional    string    query    排序属性，目前支持以下属性：
    - **create_time** : 集群的创建时间（默认）
```

## 请求示例

1. 执行 `hcloud CPCS ShowCcspClusterList --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CPCS ShowCcspClusterList --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "name": "value",
    "offset": 1,
    "service_type": "value",
    "sort_dir": "value",
    "sort_key": "value"
  }
}
```

```bash
hcloud CPCS ShowCcspClusterList --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    满足条件的集群总数
  result.[N].task_id
    string    任务ID
  result.[N].project_id
    string    项目ID
  result.[N].domain_id
    string    账号ID
  result.[N].task_details.[N]
    array<object>    任务详情
  result.[N].ccsp_id
    string    ccsp集群id
  result.[N].distributed_type
    string    分布类型
  result.[N].cluster_id
    string    集群ID
  result.[N].cluster_name
    string    集群名称
  result.[N].service_type
    string    集群所属的服务
  result.[N].type
    string    集群的类型：
    - **SHARED** : 应用共享；
    - **EXCLUSIVE** : 应用独享
  result.[N].instance_num
    integer    集群中包含的服务实例数量
  result.[N].status
    string    集群状态
  result.[N].progress_info
    string    进度信息
  result.[N].vsm_num
    integer    集群使用VSM集群的vsm实例数量
  result.[N].create_time
    integer    集群的创建时间，UNIX时间戳，单位毫秒
  result.[N].shared_ccsp
    boolean    是否共享ccsp
  result.[N].enterprise_project_id
    string    企业项目ID
  result.[N].az
    string    az
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": [
    {
      "az": null,
      "ccsp_id": "496745abc7dd44cda0d6af64555c750c",
      "cluster_id": "f05e0ae4b4bb442c82d4b8a0f16c4f84",
      "cluster_name": "fvgbhnm",
      "create_time": 1752826659000,
      "distributed_type": "NORMAL",
      "domain_id": "3bab8e245e854f68af5967c00dd43127",
      "enterprise_project_id": null,
      "instance_num": 1,
      "progress_info": null,
      "project_id": "d4e559b49b3b403da5279723299ed4a6",
      "service_type": "COLLA_SIGN",
      "shared_ccsp": true,
      "status": "RUNNING",
      "task_details": null,
      "task_id": "e864d1df-ed0f-4b99-b01a-045802ce40a0",
      "type": "EXCLUSIVE",
      "vsm_num": 1
    },
    {
      "az": null,
      "ccsp_id": "496745abc7dd44cda0d6af64555c750c",
      "cluster_id": "b60526b15c254f64ad165cc438abe75e",
      "cluster_name": "new协签",
      "create_time": 1752832663000,
      "distributed_type": "NORMAL",
      "domain_id": "3bab8e245e854f68af5967c00dd43127",
      "enterprise_project_id": null,
      "instance_num": 1,
      "progress_info": null,
      "project_id": "d4e559b49b3b403da5279723299ed4a6",
      "service_type": "COLLA_SIGN",
      "shared_ccsp": true,
      "status": "RUNNING",
      "task_details": null,
      "task_id": "88018a11-7db3-45dc-acc2-301db3347e3e",
      "type": "EXCLUSIVE",
      "vsm_num": 1
    }
  ],
  "total_num": 2
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
