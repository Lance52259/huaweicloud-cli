# ShowTrigger

获取触发器详情

- 云服务：SWR（SWR）
- 接口版本：v2
- 请求方式：`GET /v2/manage/namespaces/{{namespace}}/repos/{{repository}}/triggers/{{trigger}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --namespace
    required    string    path    组织名称。小写字母开头，后面跟小写字母、数字、小数点、下划线或中划线（其中下划线最多允许连续两个，小数点、下划线、中划线不能直接相连），小写字母或数字结尾，1-64个字符。
  --repository
    required    string    path    镜像仓库名称
  --trigger
    required    string    path    触发器名称
```

## 请求示例

```bash
hcloud SWR ShowTrigger --cli-profile=profileName --namespace=value --repository=value --trigger=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  action
    string    触发动作，update
  app_type
    string    应用类型，deployments、statefulsets
  application
    string    应用名
  cluster_id
    string    集群ID（cci时为空）
  cluster_name
    string    集群名（cci时为空）
  cluster_ns
    string    应用名所在的namespace
  condition
    string    触发条件，type为all时为.*,type为tag时为tag名,type为regular时为正则表达式
  container
    string    需更新的container名，默认为所有container
  created_at
    string    创建时间
  creator_name
    string    创建人
  enable
    string    是否生效
  name
    string    触发器名
  trigger_history.[N].action
    string    触发动作，update
  trigger_history.[N].app_type
    string    应用类型，deployments、statefulsets
  trigger_history.[N].application
    string    应用名
  trigger_history.[N].cluster_id
    string    集群ID（cci时为空）
  trigger_history.[N].cluster_name
    string    集群名（cci时为空）
  trigger_history.[N].cluster_ns
    string    应用名所在的namespace
  trigger_history.[N].condition
    string    触发条件，type为all时为.*,type为tag时为tag名,type为regular时为正则表达式
  trigger_history.[N].container
    string    需更新的container名，默认为所有container
  trigger_history.[N].created_at
    string    创建时间
  trigger_history.[N].creator_name
    string    创建人
  trigger_history.[N].detail
    string    详情
  trigger_history.[N].result
    string    更新结果，success、failed
  trigger_history.[N].tag
    string    触发的版本号
  trigger_mode
    string    触发器类型，cce、cci
  trigger_type
    string    触发条件，all、tag、regular
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "action": "update",
  "app_type": "deployments",
  "application": "cci-deployment-20204161",
  "cluster_id": "",
  "cluster_name": "",
  "cluster_ns": "cci-namespace-21539491",
  "condition": ".*",
  "container": "",
  "created_at": "2020-04-16T01:35:08.639589Z",
  "creator_name": "paas_swr_z00232859",
  "enable": "true",
  "name": "test",
  "trigger_history": [
    {
      "action": "update",
      "app_type": "deployments",
      "application": "cci-deployment-20204161",
      "cluster_id": "",
      "cluster_name": "",
      "cluster_ns": "",
      "condition": ".*",
      "container": "",
      "created_at": "2020-04-16T01:36:36.155119Z",
      "creator_name": "************",
      "detail": "xxxxxxxxxxxxxx",
      "result": "failed",
      "tag": "test"
    }
  ],
  "trigger_mode": "cci",
  "trigger_type": "all"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
