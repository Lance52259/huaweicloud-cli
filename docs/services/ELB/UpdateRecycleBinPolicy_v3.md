# UpdateRecycleBinPolicy

更新回收站的配置。若回收站未开启，则更新会报错。

- 云服务：ELB（ELB）
- 接口版本：v3
- 请求方式：`PUT /v3/{{project_id}}/elb/recycle-bin/policy`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --recycle_bin.policy.recycle_threshold_hour
    optional    integer    body    **参数解释**：允许进入回收站的最小创建时间，不足此时长则删除时不满足进入回收站的条件。
    
    **取值范围**：不涉及
  --recycle_bin.policy.retention_hour
    optional    integer    body    **参数解释**：进入回收站的最大保留时长。
    
    **取值范围**：不涉及
```

## 请求示例

```bash
hcloud ELB UpdateRecycleBinPolicy/v3 --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  recycle_bin.project_id
    string    **参数解释**：项目ID。获取方式请参见[获取项目ID](elb_fl_0008.xml)。
    
    **取值范围**：长度为32个字符，由小写字母和数字组成。
  recycle_bin.policy.recycle_threshold_hour
    integer    **参数解释**：允许进入回收站的最小创建时间，不足此时长则删除时不满足进入回收站的条件。
    
    **取值范围**：不涉及
  recycle_bin.policy.retention_hour
    integer    **参数解释**：进入回收站的最大保留时长。
    
    **取值范围**：不涉及
  recycle_bin.enable
    boolean    **参数解释**：是否启用回收站。
    
    **取值范围**：
    - true：启用回收站。
    - false：不启用回收站。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "recycle_bin": {
    "enable": true,
    "policy": {
      "recycle_threshold_hour": 20,
      "retention_hour": 20
    },
    "project_id": "7b7705dce1e847b08b3b16dda67fec24"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
