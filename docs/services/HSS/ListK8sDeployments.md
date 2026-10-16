# ListK8sDeployments

查询deployment基本信息列表。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/kubernetes/deployments`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    required    integer    query    **参数解释**:
    每页显示个数
    **约束限制**:
    必填
    **取值范围**:
    取值10-200
    **默认取值**:
    10
  --cluster_name
    optional    string    query    所属集群名称
  --deployment_name
    optional    string    query    deployment名称
  --enterprise_project_id
    optional    string    query    **参数解释**:
    企业项目ID，用于过滤不同企业项目下的资产。获取方式请参见[获取企业项目ID](hss_02_0027.xml)。
    如需查询所有企业项目下的资产请传参“all_granted_eps”。
    **约束限制**:
    开通企业项目功能后才需要配置企业项目ID参数。
    **取值范围**:
    字符长度1-256位
    **默认取值**:
    0，表示默认企业项目（default）。
  --namespace_name
    optional    string    query    命名空间名称
  --offset
    optional    integer    query    **参数解释**:
    偏移量：指定返回记录的开始位置
    **约束限制**:
    不涉及
    **取值范围**:
    最小值0，最大值2000000
    **默认取值**:
    默认为0
```

## 请求示例

1. 执行 `hcloud HSS ListK8sDeployments --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListK8sDeployments --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "cluster_name": "value",
    "deployment_name": "value",
    "enterprise_project_id": "value",
    "limit": 1,
    "namespace_name": "value",
    "offset": 1
  }
}
```

```bash
hcloud HSS ListK8sDeployments --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    deployment实例总数
  last_update_time
    integer    最近更新时间
  type
    string    资源类型，包含如下四种。
      - deploy ：无状态负载
      - sts ：有状态负载
      - job ： 普通任务
      - cronjob ：定时任务
  resources_info_list.[N].name
    string    deployment名称
  resources_info_list.[N].namespace_name
    string    命名空间名称
  resources_info_list.[N].cluster_name
    string    所属集群
  resources_info_list.[N].status
    string    状态，包含以下几种
    -Running：正常运行
    -Failed：存在异常
  resources_info_list.[N].protect_status
    string    防护状态，包含如下2种。
      - closed ：关闭。
      - opened ：开启。
  resources_info_list.[N].pods_num
    integer    实例总数
  resources_info_list.[N].image_name
    string    镜像名称
  resources_info_list.[N].match_labels.[N].key
    string    标签名称
  resources_info_list.[N].match_labels.[N].val
    string    标签值
  resources_info_list.[N].create_time
    integer    创建时间
  resources_info_list.[N].agent_installed_num
    integer    工作负载下已安装agent实例数
  resources_info_list.[N].agent_install_failed_num
    integer    工作负载下安装失败实例数
  resources_info_list.[N].agent_not_install_num
    integer    工作负载下未安装agent实例数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "last_update_time": 1719907180000,
  "resources_info_list": [
    {
      "agent_install_failed_num": 1,
      "agent_installed_num": 1,
      "agent_not_install_num": 1,
      "cluster_name": "cce-lxl-0627-2",
      "create_time": 1719907180000,
      "image_name": "cgs-provider:1.0",
      "match_labels": [
        {
          "key": "run",
          "val": "cgs-provider"
        }
      ],
      "name": "cgs-provider",
      "namespace_name": "cgs-provider",
      "pods_num": 0,
      "protect_status": "opened",
      "status": "Failed"
    }
  ],
  "total_num": 1,
  "type": "job"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
