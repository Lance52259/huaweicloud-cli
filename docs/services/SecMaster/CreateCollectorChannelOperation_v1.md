# CreateCollectorChannelOperation

执行采集通道操作

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/workspaces/{{workspace_id}}/collector/channels/{{channel_id}}/operation`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --channel_id
    required    string    path    采集通道ID
  --workspace_id
    required    string    path    工作空间ID
  --action
    optional    string    body    **参数解释**:
    节点运行状态的监控
    - START 开始
    - STOP 停止
    - REMOVE 移除
    - RESTART 重启
    - REFRESH 刷新
    - INSTALL 安装
    
    **约束限制**
    不涉及
    **取值范围**:
    - START
    - STOP
    - REMOVE
    - RESTART
    - REFRESH
    - INSTALL
    
    **默认值**
    不涉及
```

## 请求示例

```bash
hcloud SecMaster CreateCollectorChannelOperation/v1 --cli-profile=profileName --project_id=value --channel_id=value --workspace_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  success
    boolean    创建成功
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "success": true
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
