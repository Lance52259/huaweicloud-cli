# ShowProfilingDiagnosisJobResult

查询profiling诊断作业诊断结果接口用于获取指定profiling诊断作业的详细诊断结果，包括问题原因、建议解决方案等信息。该接口适用于以下场景：用户需要了解profiling诊断作业的分析结果。使用该接口的前提条件是用户已创建profiling诊断作业且具有管理员权限，同时需提供正确的作业ID。调用该接口后，用户将获得profiling诊断作业的详细诊断结果，便于进一步分析或处理。若作业ID不存在或用户无权限访问，接口将返回相应的错误信息。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/brain/profiling-diagnosis-jobs/{{job_id}}/result`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --job_id
    required    string    path    **参数解释**：作业ID。
    **约束限制**：不涉及。
    **取值范围**：长度为32的英文字符、数字的组合。
    **默认取值**：不涉及。
```

## 请求示例

```bash
hcloud ModelArts ShowProfilingDiagnosisJobResult --cli-profile=profileName --project_id=value --job_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  content
    string    **参数解释**：诊断结果。
    **取值范围**：[0,20000]。
  id
    string    **参数解释**：作业ID。
    **取值范围**：长度为[1,36]的英文字符、数字和中划线(-)的组合。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "content": "{慢卡分析:\n  描述: |\n    集群中的通信有问题，因为通信时间的最大差距已经达到：49674.78386000077ms，最小值是：85.30242ms，最大值是：49760.08628000077ms。通信最慢的10%卡信息为：step:3,rank_id:1;step:3,rank_id:2\n  建议: null\n  详情:\n    - step: 3\n      rank_id: 1\n      compute(us): 270529.4789999999\n      communication(us): 49739084.94600037\n      free(us): 96387.4330000024\n    - step: 3\n      rank_id: 2\n      compute(us): 271625.1789999995\n      communication(us): 49737229.18200052\n      free(us): 97550.2850000024\n慢链路分析:\n  描述: |\n    RDMA带宽平均值是：0.8147288288288287GB/s，但最大值是13.8166GB/s，最小值是0.0296GB/s，差距为13.786999999999999GB/s。最慢的10%卡信息为：step:0,rank_id:8;step:0,rank_id:9\n    SDMA带宽平均值是：18.963728153153152GB/s，但最大值是19.7924GB/s，最小值是18.2573GB/s，差距为1.5351GB/s。最慢的10%卡信息为：step:0,rank_id:157\n  建议: null\n  详情:\n    - step: 0\n      rank_id: 8\n      RDMA bandwidth(GB/s): 0.3148\n      RDMA size(mb): 102.284944\n      RDMA time(ms): 324.8852\n      SDMA bandwidth(GB/s): 19.3138\n      SDMA size(mb): 633.708896\n      SDMA time(ms): 32.8112\n    - step: 0\n      rank_id: 9\n      RDMA bandwidth(GB/s): 0.3148\n      RDMA size(mb): 102.284944\n      RDMA time(ms): 324.95068\n      SDMA bandwidth(GB/s): 18.7844\n      SDMA size(mb): 633.714624\n      SDMA time(ms): 33.73616\n}\n",
  "id": "f8ab3ae2-2111-4be9-a5a9-ddf84cadfd3e"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "ModelArts.60600000",
  "error_msg": "param error",
  "request_id": "52ddc05511cba830947205b703171ee7",
  "solution_msg": "Please take a rest and obtain it again.If you need more help, provide X-Request-Id=xxx and contact O\u0026M personnel."
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "ModelArts.60600000",
  "error_msg": "Incorrect token or token resolution failed",
  "request_id": "52ddc05511cba830947205b703171ee7",
  "solution_msg": "Please take a rest and obtain it again.If you need more help, provide X-Request-Id=xxx and contact O\u0026M personnel."
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "ModelArts.60600000",
  "error_msg": "X-Auth-Token is invalid in the request",
  "request_id": "52ddc05511cba830947205b703171ee7",
  "solution_msg": "Please take a rest and obtain it again.If you need more help, provide X-Request-Id=xxx and contact O\u0026M personnel."
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "ModelArts.60600000",
  "error_msg": "resource not found",
  "request_id": "52ddc05511cba830947205b703171ee7",
  "solution_msg": "Please take a rest and obtain it again.If you need more help, provide X-Request-Id=xxx and contact O\u0026M personnel."
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "ModelArts.60600000",
  "error_msg": "internal error",
  "request_id": "52ddc05511cba830947205b703171ee7",
  "solution_msg": "Please take a rest and obtain it again.If you need more help, provide X-Request-Id=xxx and contact O\u0026M personnel."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
