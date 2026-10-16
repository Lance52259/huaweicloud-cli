# ListK8sCronJobs

查询cronjobs基本信息列表。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/kubernetes/cronjobs`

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
  --cronjob_name
    optional    string    query    job名称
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

1. 执行 `hcloud HSS ListK8sCronJobs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListK8sCronJobs --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "cluster_name": "value",
    "cronjob_name": "value",
    "enterprise_project_id": "value",
    "limit": 1,
    "namespace_name": "value",
    "offset": 1
  }
}
```

```bash
hcloud HSS ListK8sCronJobs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    定时任务总量
  last_update_time
    integer    最近更新时间
  cronjob_info_list.[N].name
    string    定时任务名称
  cronjob_info_list.[N].namespace_name
    string    命名空间名称
  cronjob_info_list.[N].cluster_name
    string    所属集群
  cronjob_info_list.[N].status
    string    状态，包含以下几种
    -Running：正常运行
    -Failed：存在异常
  cronjob_info_list.[N].running_jobs_num
    integer    正在运行任务个数
  cronjob_info_list.[N].schedule
    string    任务触发周期
  cronjob_info_list.[N].image_name
    string    镜像名称
  cronjob_info_list.[N].match_labels.[N].key
    string    标签名称
  cronjob_info_list.[N].match_labels.[N].val
    string    标签值
  cronjob_info_list.[N].execute_time
    integer    最近执行时间
  cronjob_info_list.[N].create_time
    integer    创建时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "cronjob_info_list": [
    {
      "cluster_name": "glz-2451",
      "create_time": 1720765124000,
      "execute_time": 1720765124000,
      "image_name": "base-node-problem-detector:1.19.8",
      "match_labels": [
        {
          "key": "app.kubernetes.io/name",
          "val": "npd"
        }
      ],
      "name": "cceaddon-npd",
      "namespace_name": "kube-system",
      "running_jobs_num": 10,
      "schedule": "3000",
      "status": "Running"
    }
  ],
  "last_update_time": 1720765124000,
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
