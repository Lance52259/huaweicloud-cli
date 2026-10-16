# UpdateTimerRule

修改定时启停规则。

- 云服务：CAE（CAE）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/cae/timer-rules/{{timer_rule_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Environment-ID
    required    string    header    环境ID。     
    - 获取环境ID，通过《[云应用引擎API参考](https://support.huaweicloud.com/api-cae/ListEnvironments.html)》的“获取环境列表”章节获取环境信息。    
    - 请求响应成功后在响应体的items数组中的一个元素即为一个环境的信息，其中id字段即是环境ID。
  --X-Enterprise-Project-ID
    optional    string    header    企业项目ID。 
    - 创建环境时，环境会绑定企业项目ID。     
    - 最大长度36字节，带“-”连字符的UUID格式，或者是字符串“0”。    
    - 该字段不传（或传为字符串“0”）时，则查询默认企业项目下的资源。
    
    > 关于企业项目ID的获取及企业项目特性的详细信息，请参见《[企业管理服务用户指南](https://support.huaweicloud.com/usermanual-em/zh-cn_topic_0126101490.html)》。
  --timer_rule_id
    required    string    path    定时启停规则ID。
  --api_version
    required    string    body    API版本，固定值“v1”，该值不可修改。
  --kind
    required    string    body    API类型，固定值“TimerRule”，该值不可修改。
  --spec.cron
    required    string    body    cron表达式。
  --spec.effective_policy
    required    string    body    定时启停规则的定时类别: onetime/periodic。
  --spec.effective_range
    required    string    body    定时启停规则生效范围: component/application/environment。
  --spec.name
    required    string    body    定时启停规则名称。
  --spec.status
    required    string    body    定时启停规则状态（是否开启）：on/off。
  --spec.type
    required    string    body    定时启停规则的类型：stop/start。
  --spec.apps.[N].app_id
    optional    string    body    应用ID。
  --spec.apps.[N].app_name
    optional    string    body    应用名称。
  --spec.components.[N].component_id
    optional    string    body    组件ID。
  --spec.components.[N].component_name
    optional    string    body    组件名称。
```

## 请求示例

1. 执行 `hcloud CAE UpdateTimerRule --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CAE UpdateTimerRule --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "api_version": "value",
    "kind": "value",
    "spec": {
      "apps": [
        {
          "app_id": "value",
          "app_name": "value"
        }
      ],
      "components": [
        {
          "component_id": "value",
          "component_name": "value"
        }
      ],
      "cron": "value",
      "effective_policy": "value",
      "effective_range": "value",
      "name": "value",
      "status": "value",
      "type": "value"
    }
  },
  "path": {
    "project_id": "value",
    "timer_rule_id": "value"
  }
}
```

```bash
hcloud CAE UpdateTimerRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
