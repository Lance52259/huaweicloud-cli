# ListTriggersDetails

获取镜像仓库下的触发器列表

- 云服务：SWR（SWR）
- 接口版本：v2
- 请求方式：`GET /v2/manage/namespaces/{{namespace}}/repos/{{repository}}/triggers`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --namespace
    required    string    path    组织名称。小写字母开头，后面跟小写字母、数字、小数点、下划线或中划线（其中下划线最多允许连续两个，小数点、下划线、中划线不能直接相连），小写字母或数字结尾，1-64个字符。
  --repository
    required    string    path    镜像仓库名称
```

## 请求示例

```bash
hcloud SWR ListTriggersDetails --cli-profile=profileName --namespace=value --repository=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].action
    string    触发动作，update
  [N].app_type
    string    应用类型，deployments、statefulsets
  [N].application
    string    应用名
  [N].cluster_id
    string    集群ID（cci时为空）
  [N].cluster_name
    string    集群名（cci时为空）
  [N].cluster_ns
    string    应用名所在的namespace
  [N].condition
    string    触发条件，type为all时为.*,type为tag时为tag名,type为regular时为正则表达式
  [N].container
    string    需更新的container名，默认为所有container
  [N].created_at
    string    创建时间
  [N].creator_name
    string    创建人
  [N].enable
    string    是否生效
  [N].name
    string    触发器名
  [N].trigger_history.[N].action
    string    触发动作，update
  [N].trigger_history.[N].app_type
    string    应用类型，deployments、statefulsets
  [N].trigger_history.[N].application
    string    应用名
  [N].trigger_history.[N].cluster_id
    string    集群ID（cci时为空）
  [N].trigger_history.[N].cluster_name
    string    集群名（cci时为空）
  [N].trigger_history.[N].cluster_ns
    string    应用名所在的namespace
  [N].trigger_history.[N].condition
    string    触发条件，type为all时为.*,type为tag时为tag名,type为regular时为正则表达式
  [N].trigger_history.[N].container
    string    需更新的container名，默认为所有container
  [N].trigger_history.[N].created_at
    string    创建时间
  [N].trigger_history.[N].creator_name
    string    创建人
  [N].trigger_history.[N].detail
    string    详情
  [N].trigger_history.[N].result
    string    更新结果，success、failed
  [N].trigger_history.[N].tag
    string    触发的版本号
  [N].trigger_mode
    string    触发器类型，cce、cci
  [N].trigger_type
    string    触发条件，all、tag、regular
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "action": "update",
    "app_type": "deployments",
    "application": "abcde",
    "cluster_id": "******************",
    "cluster_name": "test123",
    "cluster_ns": "default",
    "condition": ".*",
    "container": "",
    "created_at": "2020-04-16T02:04:55.922236Z",
    "creator_name": "************",
    "enable": "true",
    "name": "test1",
    "trigger_history": null,
    "trigger_mode": "cce",
    "trigger_type": "all"
  }
]
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
