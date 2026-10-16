# ShowCcspCluster

查询密码服务集群信息

- 云服务：CPCS（CPCS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/dew/cpcs/cluster/{{cluster_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    密码服务集群ID
```

## 请求示例

```bash
hcloud CPCS ShowCcspCluster --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  task_id
    string    任务ID
  project_id
    string    项目ID
  domain_id
    string    账号ID
  task_details.[N]
    array<object>    任务详情
  ccsp_id
    string    ccsp集群id
  distributed_type
    string    分布类型
  cluster_id
    string    集群ID
  cluster_name
    string    集群名称
  service_type
    string    集群所属的服务
  type
    string    集群的类型：
    - **SHARED** : 应用共享；
    - **EXCLUSIVE** : 应用独享
  instance_num
    integer    集群中包含的服务实例数量
  status
    string    集群状态
  progress_info
    string    进度信息
  vsm_num
    integer    集群使用VSM集群的vsm实例数量
  create_time
    integer    集群的创建时间，UNIX时间戳，单位毫秒
  shared_ccsp
    boolean    是否共享ccsp
  enterprise_project_id
    string    企业项目ID
  az
    string    az
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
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
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
