# CreateTrigger

创建触发器

- 云服务：SWR（SWR）
- 接口版本：v2
- 请求方式：`POST /v2/manage/namespaces/{{namespace}}/repos/{{repository}}/triggers`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --namespace
    required    string    path    组织名称。小写字母开头，后面跟小写字母、数字、小数点、下划线或中划线（其中下划线最多允许连续两个，小数点、下划线、中划线不能直接相连），小写字母或数字结尾，1-64个字符。
  --repository
    required    string    path    镜像仓库名称
  --action
    required    string    body    触发动作，update
  --app_type
    required    string    body    应用类型，deployments、statefulsets
  --application
    required    string    body    应用名
  --cluster_ns
    required    string    body    应用名所在的namespace
  --condition
    required    string    body    触发条件，type为all时为.*,type为tag时为tag名,type为regular时为正则表达式
  --enable
    required    string    body    是否生效
  --name
    required    string    body    触发器名
  --trigger_type
    required    string    body    触发条件，all、tag、regular
  --cluster_id
    optional    string    body    集群ID（trigger_mode设置为cci时为空)
  --cluster_name
    optional    string    body    集群名（trigger_mode设置为cci时为空）
  --container
    optional    string    body    需更新的container名，默认为所有container
  --trigger_mode
    optional    string    body    触发器类型，cce、cci，默认为cce
```

## 请求示例

1. 执行 `hcloud SWR CreateTrigger --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SWR CreateTrigger --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "action": "value",
    "app_type": "value",
    "application": "value",
    "cluster_id": "value",
    "cluster_name": "value",
    "cluster_ns": "value",
    "condition": "value",
    "container": "value",
    "enable": "value",
    "name": "value",
    "trigger_mode": "value",
    "trigger_type": "value"
  },
  "path": {
    "namespace": "value",
    "repository": "value"
  }
}
```

```bash
hcloud SWR CreateTrigger --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
