# CreateTrigger

创建触发器

- 云服务：SWR（SWR）
- 接口版本：v2
- 请求方式：`POST /v2/manage/namespaces/{{namespace}}/repos/{{repository}}/triggers`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud SWR CreateTrigger --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SWR CreateTrigger --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "action": "string",
    "app_type": "string",
    "application": "string",
    "cluster_id": "string",
    "cluster_name": "string",
    "cluster_ns": "string",
    "condition": "string",
    "container": "string",
    "enable": "string",
    "name": "string",
    "trigger_mode": "string",
    "trigger_type": "string"
  },
  "path": {
    "namespace": "value",
    "repository": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud SWR CreateTrigger --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
