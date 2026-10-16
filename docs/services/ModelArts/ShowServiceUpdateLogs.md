# ShowServiceUpdateLogs

查询实时服务更新日志。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/services/{{service_id}}/logs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --service_id
    required    string    path    服务ID。
  --update_time
    optional    number    query    待过滤的更新时间，查询在线服务更新日志可使用，可准确过滤出某次更新任务；默认不过滤。
```

## 请求示例

```bash
hcloud ModelArts ShowServiceUpdateLogs --cli-profile=profileName --project_id=value --service_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  service_name
    string    服务名称。
  service_id
    string    服务ID。
  logs.[N].update_time
    number    更新时间，距“1970.1.1 0:0:0 UTC”的毫秒数。
  logs.[N].result
    string    更新结果，取值为：
    - SUCCESS：成功
    - FAIL：失败
    - RUNNING：运行中
  logs.[N].config.[N].model_id
    string    公共参数。模型ID。通过调用查询AI应用列表接口可以获取。
  logs.[N].config.[N].model_name
    string    模型名称。
  logs.[N].config.[N].model_version
    string    模型版本。
  logs.[N].config.[N].weight
    integer    real-time类型必选。权重百分比，分配到此模型的流量权重，仅当infer_type为real-time时需要配置，多个权重相加必须等于100；当在一个在线服务中同时配置了多个模型版本且设置不同的流量权重比例时，持续地访问此服务的预测接口，ModelArts会按此权重比例将预测请求转发到对应的模型版本实例。
  logs.[N].config.[N].specification
    string    资源规格，当infer_type为real-time/edge时会返回此值。
  logs.[N].config.[N].custom_spec.gpu_p4
    number    GPU个数，可选，默认不使用，支持配置小数，输入值不能小于0（最多支持2位小数，小数点后第3位做四舍五入处理）。
  logs.[N].config.[N].custom_spec.memory
    integer    内存，单位为MB，仅支持整数。
  logs.[N].config.[N].custom_spec.cpu
    number    CPU核数，支持配置小数，输入值不能小于0.01（最多支持2位小数，小数点后第3位做四舍五入处理）。
  logs.[N].config.[N].custom_spec.ascend_a310
    integer    Ascend芯片个数，可选，默认不使用，不支持与gpu同时配置。
  logs.[N].config.[N].envs.{*}
    string    运行模型需要的环境变量键值对。
  logs.[N].config.[N].cluster_id
    string    专属资源池ID。
  logs.[N].config.[N].instance_count
    integer    模型部署的实例数，当infer_type为real-time时会返回此值。
  logs.[N].success_num
    number    操作成功的节点数，当infer_type为edge时会返回此值。
  logs.[N].failed_num
    number    操作失败的节点数，当infer_type为edge时会返回此值。
  logs.[N].result_detail.[N].result
    boolean    操作结果，true代表成功，false表示操作失败。
  logs.[N].result_detail.[N].node_name
    string    边缘节点名称。
  logs.[N].result_detail.[N].operation
    string    操作类型，取值：
    - deploy：部署
    - delete：删除
  logs.[N].result_detail.[N].node_id
    string    边缘节点ID。在IEF上创建边缘节点后可得到。
  logs.[N].cluster_id
    string    专属资源池ID。
  logs.[N].extend_config.[N]
    array<string>    服务个性化配置。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "logs": [
    {
      "config": [
        {
          "instance_count": 1,
          "model_id": "0e07b41b-173e-42db-8c16-8e1b44cc0d44",
          "model_name": "minst",
          "model_version": "0.0.1",
          "specification": "modelarts.vm.cpu.2u",
          "weight": 100
        }
      ],
      "result": "SUCCESS",
      "update_time": 1574770228888
    }
  ],
  "service_id": "195c1f2d-136d-40af-a0f3-db5717d2634a",
  "service_name": "mnist"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
