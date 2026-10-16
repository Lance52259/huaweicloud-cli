# CreateSqlValidation

创建SQL校验

- 云服务：SecMaster（SecMaster）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/workspaces/{{workspace_id}}/siem/sql/validation`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace_id
    required    string    path    工作空间ID
  --script
    required    string    body    Job Script 作业脚本
```

## 请求示例

```bash
hcloud SecMaster CreateSqlValidation/v2 --cli-profile=profileName --project_id=value --workspace_id=value --script=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  sources.[N].project_id
    string    项目ID
  sources.[N].workspace_id
    string    工作空间ID
  sources.[N].table_id
    string    UUID
  sources.[N].table_name
    string    Table name 表名
  sources.[N].table_alias
    string    表别名
  sources.[N].directory
    string    directory 目录分组
  sources.[N].description
    string    表描述
  sources.[N].category
    string    **参数解释**:
    表类别
    - STREAMING 流式传输
    - INDEX 索引
    - APPLICATION 应用
    - TENANT_OBS 租户对象存储
    - LAKE 数据湖
    
    **约束限制**
    不涉及
    **取值范围**:
    - STREAMING
    - INDEX
    - APPLICATION
    - TENANT_OBS
    - LAKE
    
    **默认值**
    不涉及
  sources.[N].lock_status
    string    **参数解释**:
    表锁状态
    - LOCKED 已锁
    - UNLOCKED 未锁
    
    **约束限制**
    不涉及
    **取值范围**:
    - LOCKED
    - UNLOCKED
    
    **默认值**
    不涉及
  sources.[N].process_status
    string    **参数解释**:
    表处理状态
    - COMPLETED 处理完成
    - CREATING 创建中
    - UPDATING 更新中
    - DELETING 删除中
    - TRUNCATING 清空中
    - CREATE_FAILED 创建失败
    - UPDATING_FAILED 更新失败
    - DELETING_FAILED 删除失败
    - TRUNCATE_FAILED 清空失败
    
    **约束限制**
    不涉及
    **取值范围**:
    - COMPLETED
    - CREATING
    - UPDATING
    - DELETING
    - TRUNCATING
    - CREATE_FAILED
    - UPDATING_FAILED
    - DELETING_FAILED
    - TRUNCATE_FAILED
    
    **默认值**
    不涉及
  sources.[N].process_error
    string    **参数解释**:
    表处理错误
    - NONE 无
    
    **约束限制**
    不涉及
    **取值范围**:
    - NONE
    
    **默认值**
    不涉及
  sources.[N].edit_type
    string    **参数解释**:
    表编辑类型
    - MODIFIABLE 可任意修改态
    - APPENDED 追加态 (原来的内容锁定，只可追加)
    - LOCKED 锁定态 (完全锁定，不可修改)
    
    **约束限制**
    不涉及
    **取值范围**:
    - MODIFIABLE
    - APPENDED
    - LOCKED
    
    **默认值**
    不涉及
  sources.[N].format
    string    **参数解释**:
    表格式
    - JSON Json格式
    - DEBEZIUM_JSON Debezium JSON 格式
    - CSV CSV格式
    - PARQUET PARQUET格式
    - ORC ORC格式
    
    **约束限制**
    不涉及
    **取值范围**:
    - JSON
    - DEBEZIUM_JSON
    - CSV
    - PARQUET
    - ORC
    
    **默认值**
    不涉及
  sources.[N].rw_type
    string    **参数解释**:
    表读写类型
    - READ_ONLY 只读
    - READ_WRITE 读写
    - WRITE_ONLY 只写
    
    **约束限制**
    不涉及
    **取值范围**:
    - READ_ONLY
    - READ_WRITE
    - WRITE_ONLY
    
    **默认值**
    不涉及
  sources.[N].owner_type
    string    **参数解释**:
    拥有者类型
    - SYSTEM 系统
    - USER 用户
    - SYSTEM_ALLOWED_DELETE 系统可删除
    - USER_ALLOWED_DELETE 用户可删除
    
    **约束限制**
    不涉及
    **取值范围**:
    - SYSTEM
    - USER
    - SYSTEM_ALLOWED_DELETE
    - USER_ALLOWED_DELETE
    
    **默认值**
    不涉及
  sources.[N].data_layering
    string    **参数解释**:
    数据分层
    - ODS 操作数据存储层
    - DWS 数据汇总层
    - ADS 应用数据服务层
    
    **约束限制**
    不涉及
    **取值范围**:
    - ODS
    - DWS
    - ADS
    
    **默认值**
    不涉及
  sources.[N].data_classification
    string    **参数解释**:
    数据分类
    - FACTUAL_DATA 事实数据
    - DIMENSION_DATA 维度数据
    
    **约束限制**
    不涉及
    **取值范围**:
    - FACTUAL_DATA
    - DIMENSION_DATA
    
    **默认值**
    不涉及
  sources.[N].create_time
    integer    毫秒时间戳
  sources.[N].update_time
    integer    毫秒时间戳
  sources.[N].delete_time
    integer    毫秒时间戳
  sources.[N].store_size_in_bytes
    integer    已使用存储容量
  modes.[N]
    array<string>    **参数解释**:
    sql模式
    - STREAMING 流式处理
    - BATCH 批处理
    
    **约束限制**
    不涉及
    **取值范围**:
    - STREAMING
    - BATCH
    
    **默认值**
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
