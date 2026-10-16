# ShowUserAccessStages

查询接入云桌面或云应用各阶段时长数据。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/statistics/metrics/access-stages`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --transaction_id
    required    string    query    事务id。
```

## 请求示例

```bash
hcloud Workspace ShowUserAccessStages --cli-profile=profileName --project_id=value --transaction_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  username
    string    用户名。
  biz_type
    string    接入阶段 | APP、SHARE_APP - 应用 DESKTOP、VDI - 桌面。
  stages.[N].stage
    string    接入阶段 | LOGIN - 登录 PRECONNECT - 预连接 CONNECT - 正式连接 MAIN_AUTH - 主认证 MFA_AUTH - 辅助认证 CLICK_ICON - 点击应用/桌面。
  stages.[N].duration
    integer    花费时长，单位：ms。
  stages.[N].is_success
    boolean    接入阶段是否成功。
  stages.[N].start_time
    integer    开始时间戳。
  stages.[N].end_time
    integer    结束时间戳。
  stages.[N].error_code
    string    错误码。
  stages.[N].error_msg
    string    错误描述。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "biz_type": "APP",
  "stages": [
    {
      "duration": 500,
      "end_time": 1724328355052,
      "error_code": "WKS.00000000",
      "error_msg": "OK",
      "is_success": true,
      "stage": "LOGIN",
      "start_time": 1724328355052
    }
  ],
  "username": "user001"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
