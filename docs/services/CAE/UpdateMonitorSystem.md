# UpdateMonitorSystem

更新监控系统配置。

- 云服务：CAE（CAE）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/cae/monitor-system/{{monitor_system_id}}`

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
  --monitor_system_id
    required    string    path    监控系统配置ID。
  --api_version
    optional    string    body    API版本，固定值“v1”，该值不可修改。
  --kind
    optional    string    body    API类型，固定值“MonitorSystem”，该值不可修改。
  --spec.access_key
    optional    string    body    apm2访问密钥Key。
  --spec.access_token
    optional    string    body    apm2 opentelemetry接入token。
  --spec.access_value
    optional    string    body    apm2访问密钥value。
  --spec.apm_application
    optional    string    body    apm2应用。
  --spec.image_pull_policy
    optional    string    body    探针镜像更新策略。
  --spec.instrumentation
    optional    string    body    探针注入方式。
  --spec.type
    optional    string    body    采集方式。
  --spec.version
    optional    string    body    增强型探针/opentelemetry探针版本。
```

## 请求示例

1. 执行 `hcloud CAE UpdateMonitorSystem --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CAE UpdateMonitorSystem --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "api_version": "value",
    "kind": "value",
    "spec": {
      "access_key": "value",
      "access_token": "value",
      "access_value": "value",
      "apm_application": "value",
      "image_pull_policy": "value",
      "instrumentation": "value",
      "type": "value",
      "version": "value"
    }
  },
  "path": {
    "monitor_system_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud CAE UpdateMonitorSystem --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
