# ListCollectorChannels

列出采集通道列表

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/workspaces/{{workspace_id}}/collector/channels`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace_id
    required    string    path    工作空间ID
  --connection_module_id
    optional    string    query    链接模块ID
  --group_id
    optional    string    query    组ID
  --limit
    optional    integer    query    每页数量
  --offset
    optional    integer    query    第几页
  --parser_id
    optional    string    query    解析器ID
  --sort_dir
    optional    string    query    **参数解释**:
    目录排序
    - asc 升序排列
    - desc 降序排列
    
    **约束限制**
    不涉及
    **取值范围**:
    - asc
    - desc
    
    **默认值**
    不涉及
  --sort_key
    optional    string    query    排序字段
  --title
    optional    string    query    相关标题
```

## 请求示例

1. 执行 `hcloud SecMaster ListCollectorChannels/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster ListCollectorChannels/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  },
  "query": {
    "connection_module_id": "value",
    "group_id": "value",
    "limit": 1,
    "offset": 1,
    "parser_id": "value",
    "sort_dir": "value",
    "sort_key": "value",
    "title": "value"
  }
}
```

```bash
hcloud SecMaster ListCollectorChannels/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    计数
  records.[N].action
    string    **参数解释**:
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
  records.[N].channel_id
    string    UUID
  records.[N].config_status
    string    **参数解释**:
    采集通道配置状态
    - OK 完成
    - CHANGE 修改
    
    **约束限制**
    不涉及
    **取值范围**:
    - OK
    - CHANGE
    
    **默认值**
    不涉及
  records.[N].create_by
    string    Iam用户ID
  records.[N].create_by_user
    string    Iam用户名称
  records.[N].description
    string    描述信息
  records.[N].error_type
    string    **参数解释**:
    采集通道失败类型
    - SUCCESS 成功
    - FILE_UPLOAD_ERROR 文件上传失败
    - FILE_COPY_ERROR 文件复制失败
    - FILE_ZIP_ERROR 文件压缩失败
    - SALT_EXECUTE_ERROR Salt执行出错
    
    **约束限制**
    不涉及
    **取值范围**:
    - SUCCESS
    - FILE_UPLOAD_ERROR
    - FILE_COPY_ERROR
    - FILE_ZIP_ERROR
    - SALT_EXECUTE_ERROR
    
    **默认值**
    不涉及
  records.[N].health_status
    string    **参数解释**:
    采集通道监控状态
    - SUCCESS_PART 部分运行
    - SUCCESS_ALL 全部运行
    - SUCCESS_NO 没有运行
    
    **约束限制**
    不涉及
    **取值范围**:
    - SUCCESS_PART
    - SUCCESS_ALL
    - SUCCESS_NO
    
    **默认值**
    不涉及
  records.[N].input_id
    string    UUID
  records.[N].input_name
    string    所属租户名称
  records.[N].install_status
    string    **参数解释**:
    采集通道下发
    - READY 等待下发
    - ALL_SUCCESS 全部成功
    - PARTIAL_SUCCESS 部分成功
    - EXCEPTION 异常
    
    **约束限制**
    不涉及
    **取值范围**:
    - READY
    - ALL_SUCCESS
    - PARTIAL_SUCCESS
    - EXCEPTION
    
    **默认值**
    不涉及
  records.[N].install_time
    integer    毫秒时间戳
  records.[N].node_refer_count
    integer    关联的节点个数
  records.[N].operation_status
    string    **参数解释**:
    采集通道部署的进度
    - READY 等待部署
    - START 开始部署
    - SUCCESS 部署成功
    - FAIL 部署失败
    
    **约束限制**
    不涉及
    **取值范围**:
    - READY
    - START
    - SUCCESS
    - FAIL
    
    **默认值**
    不涉及
  records.[N].output_id
    string    UUID
  records.[N].output_name
    string    所属租户名称
  records.[N].parser_id
    string    UUID
  records.[N].parser_name
    string    所属租户名称
  records.[N].read_write.accept_count
    integer    数值
  records.[N].read_write.accept_rate
    integer    数值
  records.[N].read_write.channel_id
    string    UUID
  records.[N].read_write.channel_instance_count
    integer    采集通道实例的数量
  records.[N].read_write.heart_beat
    string    **参数解释**:
    节点是否成功收到心跳信号
    - ONLINE 在线
    - OFFLINE 离线
    
    **约束限制**
    不涉及
    **取值范围**:
    - ONLINE
    - OFFLINE
    
    **默认值**
    不涉及
  records.[N].read_write.heart_beat_time
    integer    最后一次接收到心跳信号的时间
  records.[N].read_write.latest_transmission_time
    string    最后一次传输的时间
  records.[N].read_write.minion_id
    string    UUID
  records.[N].read_write.send_count
    integer    数值
  records.[N].read_write.send_rate
    integer    数值
  records.[N].title
    string    相关标题
  records.[N].update_time
    integer    毫秒时间戳
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 11,
  "records": [
    {
      "action": "REMOVE",
      "channel_id": "dc15b7fa-6dd0-4f12-8e35-4146d129a2c6",
      "config_status": "OK",
      "create_by": "w3_sec_ops_02:w3_ops:y*****54",
      "create_by_user": "w3_sso_secmaster_ops_02",
      "description": "",
      "error_type": "SUCCESS",
      "health_status": "SUCCESS_ALL",
      "input_id": "ccec32f9-bcb1-4f9c-91c6-09a3cb73d036",
      "input_name": "udp-test",
      "install_status": "READY",
      "install_time": 0,
      "node_refer_count": 1,
      "operation_status": "START",
      "output_id": "4e1f7633-4444-461e-ac5a-51a78e2d8f5e",
      "output_name": "tianjingle",
      "parser_id": "a009aa99-3521-4ec0-8827-811e277515b1",
      "parser_name": "quick",
      "read_write": {
        "accept_count": 0,
        "accept_rate": 0,
        "channel_instance_count": 0,
        "heart_beat": "OFFLINE",
        "heart_beat_time": 0,
        "send_count": 0,
        "send_rate": 0
      },
      "title": "test02",
      "update_time": 1761202170896
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
