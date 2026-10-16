# CreateMemberHealthCheckJob

创建后端服务器检测任务。包括后端服务器的配置、ACL规则和安全组规则检查。

- 云服务：ELB（ELB）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/elb/members/{{member_id}}/health-check`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --member_id
    required    string    path    **参数解释**：后端服务器ID。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --member_check.listener_id
    optional    string    body    **参数解释**：后端服务器所关联的监听器，查询在该监听器下后端服务器的状态。
    
    **取值范围**：不涉及
  --member_check.subject
    optional    string    body    参数法解释：检查项。
    
    **取值范围**：
    - securityGroup：安全组检查。
    - networkAcl：子网ACL配置检查。
    - config：健康检查端口配置检查。
    - all：所有检查项。
```

## 请求示例

```bash
hcloud ELB CreateMemberHealthCheckJob/v3 --cli-profile=profileName --project_id=value --member_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  member_check.job_id
    string    **参数解释**：任务ID，根据该任务ID可以查询到任务执行结果。
    
    **取值范围**：不涉及
  request_id
    string    **参数解释**：请求ID。
    
    **取值范围**：由数字、小写字母和中划线（-）组成的字符串，自动生成。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "member_check": {
    "job_id": "919221ce-0011-4558-81ca-2866e6e68a27"
  },
  "request_id": "9869f52f-b740-4075-bb29-6dd0008a1f1d"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
