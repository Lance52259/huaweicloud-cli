# ChangeDeploymentSolution

形态变更，用于变更实例的部署形态。

- 云服务：GaussDBforopenGauss（GaussDBforopenGauss）
- 接口版本：v3
- 请求方式：`PUT /v3/{{project_id}}/instances/{{instance_id}}/deployment/solution`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    **参数解释**:
    语言。
    **约束限制**:
    不涉及。
    **取值范围**:
    - zh-cn
    - en-us
    
    **默认取值**:
    en-us
  --instance_id
    required    string    path    **参数解释**:
    实例ID，此参数是用户创建实例的唯一标识。
    **约束限制**:
    不涉及。
    **取值范围**:
    只能由英文字母、数字组成，且长度为36个字符。
    **默认取值**:
    不涉及。
  --availability_zone
    required    string    body    **参数解释**:
    部署可用区，多个可用区以英文逗号","隔开。
    **约束限制**:
    必填。不可包含 []()^%&\\'`|";=?$<> 等特殊字符。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
  --solution
    required    string    body    **参数解释**:
    变更后的目标部署形态。
    **约束限制**:
    必填。取值需为当前实例允许变更的目标形态。
    **取值范围**:
    - logger：一主一备一日志节点
    - triset：一主两备三节点
    
    **默认取值**:
    不涉及。
  --logger_az
    optional    string    body    **参数解释**:
    日志可用区。
    **约束限制**:
    带日志节点的部署形态（如 logger）需要传该参数。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
  --master_az
    optional    string    body    **参数解释**:
    主可用区。
    **约束限制**:
    不填时默认使用当前主可用区。
    **取值范围**:
    不涉及。
    **默认取值**:
    当前实例的主可用区。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud GaussDBforopenGauss ChangeDeploymentSolution --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDBforopenGauss ChangeDeploymentSolution --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "availability_zone": "az0.dc0,BMS_az7.dc2,BMS_az8.dc2",
    "logger_az": "BMS_az7.dc2",
    "master_az": "az0.dc0",
    "solution": "logger"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud GaussDBforopenGauss ChangeDeploymentSolution --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 202）字段：

```text
  job_id
    string    **参数解释**:
    形态变更的任务ID。
    **取值范围**:
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "job_id": "9cb66b27111669609799e022d08d6c3a"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
