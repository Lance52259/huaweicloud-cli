# CreateExecuteJob

在MRS集群中新增并提交一个作业。

需要先在集群详情页的“概览”页签，单击“IAM用户同步”右侧的“同步”进行IAM用户同步，然后再通过该接口提交作业。

如需使用OBS加密功能，请先参考“MRS用户指南 > 管理现有集群 > 作业管理 > 使用OBS加密数据运行作业”页面进行相关配置后，再调用API接口运行作业。

所有示例中涉及的OBS路径、样例文件及终端节点和AKSK，请提前准备并在提交请求时根据实际情况替换。

- 云服务：MRS（MRS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/clusters/{{cluster_id}}/job-executions`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    集群ID。获取方法，请参见[获取集群ID](https://support.huaweicloud.com/api-mrs/mrs_02_9001.html)。
  --job_name
    required    string    body    作业名称，只能由字母、数字、中划线和下划线组成，并且长度为1～64个字符。
    说明：
    不同作业的名称允许相同，但不建议设置相同。
  --job_type
    required    string    body    作业类型:
    - MapReduce
    - SparkSubmit
    - SparkPython：该类型作业将转换为SparkSubmit类型提交，MRS控制台界面的作业类型展示为SparkSubmit，通过接口查询作业列表信息时作业类型请选择SparkSubmit。
    - HiveScript
    - HiveSql
    - DistCp，导入、导出数据。
    - SparkScript
    - SparkSql
    - Flink
  --arguments.[N]
    optional    array<string>    body    程序执行的关键参数，该参数由用户程序内的函数指定，MRS只负责参数的传入。
    最多为150000字符，不能包含;|&>'<$!\"\特殊字符，可为空。
    说明：
    - 若输入带有敏感信息（如登录密码）的参数可能在作业详情展示和日志打印中存在暴露的风险，请谨慎操作。
    - 提交HiveScript或HiveSql类型的作业时如需以“obs://”开头格式访问存储在OBS上的文件，请在Hive服务配置页面搜索参数“core.site.customized.configs”，新增OBS的endpoint配置项，参数为“fs.obs.endpoint”，值请输入OBS对应的endpoint，具体请参考[终端节点](https://support.huaweicloud.com/api-mrs/mrs_02_0003.html)。
  --properties.{*}
    optional    string    body    程序系统参数。
    最多为2048字符，不能包含><|'`&!\特殊字符，可为空。
```

## 请求示例

1. 执行 `hcloud MRS CreateExecuteJob/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MRS CreateExecuteJob/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "arguments": [
      {}
    ],
    "job_name": "value",
    "job_type": "value",
    "properties": {
      "{*}": "value"
    }
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud MRS CreateExecuteJob/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 202）字段：

```text
  job_submit_result.job_id
    string    作业ID。
  job_submit_result.state
    string    作业提交状态。
    枚举值：
    - COMPLETE：作业提交完成。
    - FAILED：作业提交失败。
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "job_submit_result": {
    "job_id": "44b37a20-ffe8-42b1-b42b-78a5978d7e40",
    "state": "COMPLETE"
  }
}
```
### 错误响应示例（HTTP 500）

```json
{
  "job_submit_result": {
    "error_code": "0168",
    "error_msg": "不能提交Hive相关作业"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
