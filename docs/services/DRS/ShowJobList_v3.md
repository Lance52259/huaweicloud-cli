# ShowJobList

查询租户任务列表，可以根据引擎类型，网络类型，任务状态，任务名称，任务ID进行查询。

- 云服务：DRS（DRS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/jobs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    **参数解释**：
    
    请求语言类型。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - en-us：英文
    - zh-cn：中文
    
    **默认取值**：
    
    en-us
  --db_use_type
    required    string    body    **参数解释**：
    
    迁移任务的业务场景类型。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - migration：实时迁移
    - sync：实时同步
    - cloudDataGuard：实时灾备
    
    **默认取值**：
    
    不涉及
  --cur_page
    optional    integer    body    **参数解释**：
    
    当前页码，用于分页查询时指定返回第几页的数据。填0可获取全部数据项。
    
    **约束限制**：
    
    - 当per_page填0时，cur_page只能填0或1。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    1
  --engine_type
    optional    string    body    **参数解释**：
    
    DRS任务引擎类型。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - mysql：MySQL到MySQL迁移，MySQL到MySQL同步
    - mongodb：MongoDB到DDS迁移与同步
    - cloudDataGuard-mysql：MySQL到MySQL灾备
    - gaussdbv5：GaussDB同步
    - mysql-to-kafka：MySQL到Kafka同步
    - taurus-to-kafka：TaurusDB到Kafka同步
    - gaussdbv5ha-to-kafka：GaussDB集中式版到Kafka同步
    - postgresql：PostgreSQL到PostgreSQL同步
    
    **默认取值**：
    
    不涉及
  --enterprise_project_id
    optional    string    body    **参数解释**：
    
    企业项目ID，用于按企业项目过滤查询结果。
    
    **约束限制**：
    
    - 不传值时设置为null，不能设置为空字符串。
    - 当企业项目开关打开时，可以传值。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    null
  --instance_ids.[N]
    optional    array<string>    body    **参数解释**：
    
    数据库实例ID列表，用于按数据库实例过滤查询结果。
    
    **约束限制**：
    
    - 最多支持10个实例ID。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    null，表示不使用数据库实例ID过滤
  --instance_ip
    optional    string    body    **参数解释**：
    
    DRS绑定的数据库实例IP，用于按数据库实例IP过滤查询结果。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    空字符串，表示不使用DRS绑定数据库IP过滤
  --name
    optional    string    body    **参数解释**：
    
    任务名称或ID，用于按任务名称或ID过滤查询结果。支持传入多个任务ID，逗号分隔，最多100个。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  --net_type
    optional    string    body    **参数解释**：
    
    任务使用的网络类型。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - vpn：虚拟专用网络
    - vpc：虚拟私有云
    - eip：弹性公网IP
    
    **默认取值**：
    
    不涉及
  --per_page
    optional    integer    body    **参数解释**：
    
    每页返回的记录数，用于分页查询时控制每页数据量。
    
    **约束限制**：
    
    - 填0时，cur_page只能填0或1。
    
    **取值范围**：
    
    0-100。
    
    **默认取值**：
    
    10
  --service_name
    optional    string    body    **参数解释**：
    
    服务名称，开启EPS（企业项目服务）时使用。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - eps：企业项目服务
    
    **默认取值**：
    
    不涉及
  --status
    optional    string    body    **参数解释**：
    
    任务当前运行状态，用于按任务状态过滤查询结果。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - CREATING：创建中
    - CREATE_FAILED：创建失败
    - CONFIGURATION：配置中
    - STARTJOBING：启动中
    - WAITING_FOR_START：等待启动中
    - START_JOB_FAILED：启动失败
    - PAUSING：已暂停
    - FULL_TRANSFER_STARTED：全量开始，灾备场景下为初始化
    - FULL_TRANSFER_FAILED：全量失败，灾备场景下为初始化失败
    - FULL_TRANSFER_COMPLETE：全量完成，灾备场景下为初始化完成
    - INCRE_TRANSFER_STARTED：增量开始，灾备场景下为灾备中
    - INCRE_TRANSFER_FAILED：增量失败，灾备场景下为灾备异常
    - RELEASE_RESOURCE_STARTED：结束任务中
    - RELEASE_RESOURCE_FAILED：结束任务失败
    - RELEASE_RESOURCE_COMPLETE：已结束
    - REBUILD_NODE_STARTED：故障恢复中
    - REBUILD_NODE_FAILED：故障恢复失败
    - CHANGE_JOB_STARTED：任务变更中
    - CHANGE_JOB_FAILED：任务变更失败
    - DELETED：已删除
    - CHILD_TRANSFER_STARTING：再编辑子任务启动中
    - CHILD_TRANSFER_STARTED：再编辑子任务迁移中
    - CHILD_TRANSFER_COMPLETE：再编辑子任务迁移完成
    - CHILD_TRANSFER_FAILED：再编辑子任务迁移失败
    - RELEASE_CHILD_TRANSFER_STARTED：再编辑子任务结束中
    - RELEASE_CHILD_TRANSFER_COMPLETE：再编辑子任务已结束
    - NODE_UPGRADE_START：升级开始
    - NODE_UPGRADE_COMPLETE：升级完成
    - NODE_UPGRADE_FAILED：升级失败
    
    **默认取值**：
    
    不涉及
  --tags.{*}
    optional    string    body    **参数解释**：
    
    标签信息，用于按标签过滤查询结果，格式为key/value键值对。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
```

## 请求示例

1. 执行 `hcloud DRS ShowJobList/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DRS ShowJobList/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "cur_page": 1,
    "db_use_type": "value",
    "engine_type": "value",
    "enterprise_project_id": "value",
    "instance_ids": [
      {}
    ],
    "instance_ip": "value",
    "name": "value",
    "net_type": "value",
    "per_page": 1,
    "service_name": "value",
    "status": "value",
    "tags": {
      "{*}": "value"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DRS ShowJobList/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_record
    integer    **参数解释**：
    
    任务总数，表示满足查询条件的任务记录总数量。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  jobs.[N].id
    string    **参数解释**：
    
    任务ID，用于唯一标识一个数据复制任务。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  jobs.[N].name
    string    **参数解释**：
    
    任务名称，用于标识和区分不同的数据复制任务。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  jobs.[N].status
    string    **参数解释**：
    
    任务当前运行状态。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - CREATING：创建中
    - CREATE_FAILED：创建失败
    - CONFIGURATION：配置中
    - STARTJOBING：启动中
    - WAITING_FOR_START：等待启动中
    - START_JOB_FAILED：启动失败
    - PAUSING：已暂停
    - FULL_TRANSFER_STARTED：全量开始，灾备场景下为初始化
    - FULL_TRANSFER_FAILED：全量失败，灾备场景下为初始化失败
    - FULL_TRANSFER_COMPLETE：全量完成，灾备场景下为初始化完成
    - INCRE_TRANSFER_STARTED：增量开始，灾备场景下为灾备中
    - INCRE_TRANSFER_FAILED：增量失败，灾备场景下为灾备异常
    - RELEASE_RESOURCE_STARTED：结束任务中
    - RELEASE_RESOURCE_FAILED：结束任务失败
    - RELEASE_RESOURCE_COMPLETE：已结束
    - REBUILD_NODE_STARTED：故障恢复中
    - REBUILD_NODE_FAILED：故障恢复失败
    - CHANGE_JOB_STARTED：任务变更中
    - CHANGE_JOB_FAILED：任务变更失败
    - DELETED：已删除
    - CHILD_TRANSFER_STARTING：再编辑子任务启动中
    - CHILD_TRANSFER_STARTED：再编辑子任务迁移中
    - CHILD_TRANSFER_COMPLETE：再编辑子任务迁移完成
    - CHILD_TRANSFER_FAILED：再编辑子任务迁移失败
    - RELEASE_CHILD_TRANSFER_STARTED：再编辑子任务结束中
    - RELEASE_CHILD_TRANSFER_COMPLETE：再编辑子任务已结束
    - NODE_UPGRADE_START：升级开始
    - NODE_UPGRADE_COMPLETE：升级完成
    - NODE_UPGRADE_FAILED：升级失败
    
    **默认取值**：
    
    不涉及
  jobs.[N].create_time
    string    **参数解释**：
    
    任务的创建时间，表示任务首次被创建的时间戳。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  jobs.[N].description
    string    **参数解释**：
    
    任务的描述信息，用于说明任务用途或备注。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  jobs.[N].engine_type
    string    **参数解释**：
    
    DRS任务引擎类型。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - cloudDataGuard-cassandra：Cassandra灾备
    - cloudDataGuard-ddm：DDM灾备
    - cloudDataGuard-taurus-to-mysql：TaurusDB到MySQL灾备
    - cloudDataGuard-mysql：MySQL灾备
    - cloudDataGuard-mysql-to-taurus：MySQL到TaurusDB灾备
    
    **默认取值**：
    
    不涉及
  jobs.[N].net_type
    string    **参数解释**：
    
    任务使用的网络类型。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - vpn：虚拟专用网络
    - vpc：虚拟私有云
    - eip：弹性公网IP
    
    **默认取值**：
    
    不涉及
  jobs.[N].billing_tag
    boolean    **参数解释**：
    
    任务的计费模式标识，用于标识该任务当前是否处于计费状态。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - true：计费中
    - false：不计费
    
    **默认取值**：
    
    不涉及
  jobs.[N].job_direction
    string    **参数解释**：
    
    任务的迁移方向。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - up：入云，灾备场景时对应本云为备
    - down：出云，灾备场景时对应本云为主
    
    **默认取值**：
    
    不涉及
  jobs.[N].db_use_type
    string    **参数解释**：
    
    迁移任务的业务场景类型。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - migration：实时迁移
    - sync：实时同步
    - cloudDataGuard：实时灾备
    
    **默认取值**：
    
    不涉及
  jobs.[N].task_type
    string    **参数解释**：
    
    任务迁移模式，指定数据复制任务的执行方式。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - FULL_TRANS：全量迁移，仅迁移历史数据
    - FULL_INCR_TRANS：全量+增量迁移，先迁移历史数据再持续同步增量
    - INCR_TRANS：增量迁移，仅同步数据变更
    
    **默认取值**：
    
    不涉及
  jobs.[N].children.[N].billing_tag
    boolean    **参数解释**：
    
    任务的计费模式标识，用于标识该任务当前是否处于计费状态。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - true：计费中
    - false：不计费
    
    **默认取值**：
    
    不涉及
  jobs.[N].children.[N].create_time
    string    **参数解释**：
    
    子任务的创建时间，表示任务首次被创建的时间戳。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  jobs.[N].children.[N].db_use_type
    string    **参数解释**：
    
    迁移任务的业务场景类型。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - migration：实时迁移
    - sync：实时同步
    - cloudDataGuard：实时灾备
    
    **默认取值**：
    
    不涉及
  jobs.[N].children.[N].description
    string    **参数解释**：
    
    子任务的描述信息，用于说明任务用途或备注。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  jobs.[N].children.[N].engine_type
    string    **参数解释**：
    
    DRS任务引擎类型。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - cloudDataGuard-cassandra：Cassandra灾备
    - cloudDataGuard-ddm：DDM灾备
    - cloudDataGuard-taurus-to-mysql：TaurusDB到MySQL灾备
    - cloudDataGuard-mysql：MySQL灾备
    - cloudDataGuard-mysql-to-taurus：MySQL到TaurusDB灾备
    
    **默认取值**：
    
    不涉及
  jobs.[N].children.[N].error_msg
    string    **参数解释**：
    
    错误详细信息，当任务执行失败时返回的具体错误描述。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  jobs.[N].children.[N].id
    string    **参数解释**：
    
    子任务ID，用于唯一标识一个数据复制子任务。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  jobs.[N].children.[N].job_direction
    string    **参数解释**：
    
    子任务的迁移方向。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - up：入云，灾备场景时对应本云为备
    - down：出云，灾备场景时对应本云为主
    - no-dbs：自建
    
    **默认取值**：
    
    不涉及
  jobs.[N].children.[N].name
    string    **参数解释**：
    
    子任务名称，用于标识和区分不同的数据复制子任务。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  jobs.[N].children.[N].net_type
    string    **参数解释**：
    
    子任务使用的网络类型。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - vpn：虚拟专用网络
    - vpc：虚拟私有云
    - eip：弹性公网IP
    
    **默认取值**：
    
    不涉及
  jobs.[N].children.[N].node_newFramework
    boolean    **参数解释**：
    
    标识子任务是否使用新框架执行。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - true：使用新框架
    - false：使用旧框架
    
    **默认取值**：
    
    不涉及
  jobs.[N].children.[N].status
    string    **参数解释**：
    
    子任务当前运行状态。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - CREATING：创建中
    - CREATE_FAILED：创建失败
    - CONFIGURATION：配置中
    - STARTJOBING：启动中
    - WAITING_FOR_START：等待启动中
    - START_JOB_FAILED：启动失败
    - PAUSING：已暂停
    - FULL_TRANSFER_STARTED：全量开始，灾备场景下为初始化
    - FULL_TRANSFER_FAILED：全量失败，灾备场景下为初始化失败
    - FULL_TRANSFER_COMPLETE：全量完成，灾备场景下为初始化完成
    - INCRE_TRANSFER_STARTED：增量开始，灾备场景下为灾备中
    - INCRE_TRANSFER_FAILED：增量失败，灾备场景下为灾备异常
    - RELEASE_RESOURCE_STARTED：结束任务中
    - RELEASE_RESOURCE_FAILED：结束任务失败
    - RELEASE_RESOURCE_COMPLETE：已结束
    - REBUILD_NODE_STARTED：故障恢复中
    - REBUILD_NODE_FAILED：故障恢复失败
    - CHANGE_JOB_STARTED：任务变更中
    - CHANGE_JOB_FAILED：任务变更失败
    - DELETED：已删除
    - CHILD_TRANSFER_STARTING：再编辑子任务启动中
    - CHILD_TRANSFER_STARTED：再编辑子任务迁移中
    - CHILD_TRANSFER_COMPLETE：再编辑子任务迁移完成
    - CHILD_TRANSFER_FAILED：再编辑子任务迁移失败
    - RELEASE_CHILD_TRANSFER_STARTED：再编辑子任务结束中
    - RELEASE_CHILD_TRANSFER_COMPLETE：再编辑子任务已结束
    - NODE_UPGRADE_START：升级开始
    - NODE_UPGRADE_COMPLETE：升级完成
    - NODE_UPGRADE_FAILED：升级失败
    
    **默认取值**：
    
    不涉及
  jobs.[N].children.[N].task_type
    string    **参数解释**：
    
    子任务迁移模式，指定数据复制任务的执行方式。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - FULL_TRANS：全量迁移，仅迁移历史数据
    - FULL_INCR_TRANS：全量+增量迁移，先迁移历史数据再持续同步增量
    - INCR_TRANS：增量迁移，仅同步数据变更
    
    **默认取值**：
    
    不涉及
  jobs.[N].children.[N].job_action.available_actions.[N]
    array<string>    **参数解释**：
    
    任务当前可执行的操作命令集合，表示该任务当前允许进行的操作。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - CREATE：创建任务
    - CHOOSE_OBJECT：选择对象
    - PRE_CHECK：预检查
    - CHANGE_MODE：修改任务模式
    - FREE_RESOURCE：释放资源
    - MODIFY_DB_CONFIG：修改数据库配置
    - RESET_DB_PWD：重置数据库密码（源库、目标库）
    - MODIFY_CONFIGURATION：修改任务配置
    - PAUSE：暂停任务
    - START：启动任务
    - CHANGE：修改任务
    - RETRY：重试任务
    - RESET：重置任务
    - DELETE：删除任务
    - QUERY_PRE_CHECK：预检查
    - SWITCH_OVER：容灾倒换
    - START_INCR：CASSANDRA启动增量任务
    - MODIFY_TASK_NUMBER：CASSANDRA修改线程数配置
    - CONTINUE_JOB：oracle-GaussDB分布式:启动失败或者停止的任务
    - STOP_JOB：oracle-GaussDB分布式:停止任务
    - CONTINUE_CAPTURE：oracle-GaussDB分布式:启动抓取
    - STOP_CAPTURE：oracle-GaussDB分布式:停止抓取
    - CONTINUE_APPLY：oracle-GaussDB分布式:启动回放
    - STOP_APPLY：oracle-GaussDB分布式:停止回放
    - PAY_ORDER：包年包月支付订单
    - UNSUBSCRIBE：包年包月退订
    - TO_PERIOD：转包周期
    - TO_RENEW：包周期续费
    - ORDER_INFO：订单详情
    - CHANGE_FLAVOR：规格变更
    - CLONE：克隆任务
    
    **默认取值**：
    
    不涉及
  jobs.[N].children.[N].job_action.unavailable_actions.[N]
    array<string>    **参数解释**：
    
    任务当前不可执行的操作命令集合，表示该任务当前不允许进行的操作。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - CREATE：创建任务
    - CHOOSE_OBJECT：选择对象
    - PRE_CHECK：预检查
    - CHANGE_MODE：修改任务模式
    - FREE_RESOURCE：释放资源
    - MODIFY_DB_CONFIG：修改数据库配置
    - RESET_DB_PWD：重置数据库密码（源库、目标库）
    - MODIFY_CONFIGURATION：修改任务配置
    - PAUSE：暂停任务
    - START：启动任务
    - CHANGE：修改任务
    - RETRY：重试任务
    - RESET：重置任务
    - DELETE：删除任务
    - QUERY_PRE_CHECK：预检查
    - SWITCH_OVER：容灾倒换
    - START_INCR：CASSANDRA启动增量任务
    - MODIFY_TASK_NUMBER：CASSANDRA修改线程数配置
    - CONTINUE_JOB：oracle-GaussDB分布式:启动失败或者停止的任务
    - STOP_JOB：oracle-GaussDB分布式:停止任务
    - CONTINUE_CAPTURE：oracle-GaussDB分布式:启动抓取
    - STOP_CAPTURE：oracle-GaussDB分布式:停止抓取
    - CONTINUE_APPLY：oracle-GaussDB分布式:启动回放
    - STOP_APPLY：oracle-GaussDB分布式:停止回放
    - PAY_ORDER：包年包月支付订单
    - UNSUBSCRIBE：包年包月退订
    - TO_PERIOD：转包周期
    - TO_RENEW：包周期续费
    - ORDER_INFO：订单详情
    - CHANGE_FLAVOR：规格变更
    - CLONE：克隆任务
    
    **默认取值**：
    
    不涉及
  jobs.[N].children.[N].job_action.current_action
    string    **参数解释**：
    
    任务当前正在执行的操作命令。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - SWITCH_OVER：灾备倒换中
    - STOP_JOB：任务暂停中
    
    **默认取值**：
    
    不涉及
  jobs.[N].node_newFramework
    boolean    **参数解释**：
    
    标识任务是否使用新框架执行。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - true：使用新框架
    - false：使用旧框架
    
    **默认取值**：
    
    不涉及
  jobs.[N].job_action.available_actions.[N]
    array<string>    **参数解释**：
    
    任务当前可执行的操作命令集合，表示该任务当前允许进行的操作。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - CREATE：创建任务
    - CHOOSE_OBJECT：选择对象
    - PRE_CHECK：预检查
    - CHANGE_MODE：修改任务模式
    - FREE_RESOURCE：释放资源
    - MODIFY_DB_CONFIG：修改数据库配置
    - RESET_DB_PWD：重置数据库密码（源库、目标库）
    - MODIFY_CONFIGURATION：修改任务配置
    - PAUSE：暂停任务
    - START：启动任务
    - CHANGE：修改任务
    - RETRY：重试任务
    - RESET：重置任务
    - DELETE：删除任务
    - QUERY_PRE_CHECK：预检查
    - SWITCH_OVER：容灾倒换
    - START_INCR：CASSANDRA启动增量任务
    - MODIFY_TASK_NUMBER：CASSANDRA修改线程数配置
    - CONTINUE_JOB：oracle-GaussDB分布式:启动失败或者停止的任务
    - STOP_JOB：oracle-GaussDB分布式:停止任务
    - CONTINUE_CAPTURE：oracle-GaussDB分布式:启动抓取
    - STOP_CAPTURE：oracle-GaussDB分布式:停止抓取
    - CONTINUE_APPLY：oracle-GaussDB分布式:启动回放
    - STOP_APPLY：oracle-GaussDB分布式:停止回放
    - PAY_ORDER：包年包月支付订单
    - UNSUBSCRIBE：包年包月退订
    - TO_PERIOD：转包周期
    - TO_RENEW：包周期续费
    - ORDER_INFO：订单详情
    - CHANGE_FLAVOR：规格变更
    - CLONE：克隆任务
    
    **默认取值**：
    
    不涉及
  jobs.[N].job_action.unavailable_actions.[N]
    array<string>    **参数解释**：
    
    任务当前不可执行的操作命令集合，表示该任务当前不允许进行的操作。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - CREATE：创建任务
    - CHOOSE_OBJECT：选择对象
    - PRE_CHECK：预检查
    - CHANGE_MODE：修改任务模式
    - FREE_RESOURCE：释放资源
    - MODIFY_DB_CONFIG：修改数据库配置
    - RESET_DB_PWD：重置数据库密码（源库、目标库）
    - MODIFY_CONFIGURATION：修改任务配置
    - PAUSE：暂停任务
    - START：启动任务
    - CHANGE：修改任务
    - RETRY：重试任务
    - RESET：重置任务
    - DELETE：删除任务
    - QUERY_PRE_CHECK：预检查
    - SWITCH_OVER：容灾倒换
    - START_INCR：CASSANDRA启动增量任务
    - MODIFY_TASK_NUMBER：CASSANDRA修改线程数配置
    - CONTINUE_JOB：oracle-GaussDB分布式:启动失败或者停止的任务
    - STOP_JOB：oracle-GaussDB分布式:停止任务
    - CONTINUE_CAPTURE：oracle-GaussDB分布式:启动抓取
    - STOP_CAPTURE：oracle-GaussDB分布式:停止抓取
    - CONTINUE_APPLY：oracle-GaussDB分布式:启动回放
    - STOP_APPLY：oracle-GaussDB分布式:停止回放
    - PAY_ORDER：包年包月支付订单
    - UNSUBSCRIBE：包年包月退订
    - TO_PERIOD：转包周期
    - TO_RENEW：包周期续费
    - ORDER_INFO：订单详情
    - CHANGE_FLAVOR：规格变更
    - CLONE：克隆任务
    
    **默认取值**：
    
    不涉及
  jobs.[N].job_action.current_action
    string    **参数解释**：
    
    任务当前正在执行的操作命令。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - SWITCH_OVER：灾备倒换中
    - STOP_JOB：任务暂停中
    
    **默认取值**：
    
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "jobs": [
    {
      "billing_tag": false,
      "create_time": "2020-12-21 10:57:49",
      "db_use_type": "migration",
      "description": "",
      "engine_type": "mysql",
      "error_msg": "service LOGMANAGER failed, cause by: Unable to connect to DBMS: url=jdbc:mysql://172.22.74.56:3306?useUnicode=true\u0026allowLoadLocalInfile=false\u0026characterEncoding=UTF-8\u0026connectTimeout=5000\u0026useSSL=false\u0026allowPublicKeyRetrieval=true\u0026verifyServerCertificate=false\u0026serverTimezone=UTC user=root",
      "id": "24834eb6-be30-464e-a299-f7aa730jb101",
      "job_action": {
        "available_actions": [
          "CREATE",
          "CHOOSE_OBJECT",
          "PRE_CHECK",
          "CHANGE_MODE",
          "FREE_RESOURCE",
          "MODIFY_DB_CONFIG",
          "RESET_DB_PWD",
          "MODIFY_CONFIGURATION",
          "PAUSE",
          "RETRY",
          "RESET"
        ],
        "unavailable_actions": [
          "START",
          "CHANGE",
          "DELETE",
          "QUERY_PRE_CHECK",
          "SWITCH_OVER",
          "MODIFY_SPECIFICATION_ID",
          "START_INCR",
          "MODIFY_TASK_NUMBER",
          "CONTINUE_JOB",
          "STOP_JOB",
          "CONTINUE_CAPTURE",
          "STOP_CAPTURE",
          "CONTINUE_APPLY",
          "API_CONFIGURATION_ACTION",
          "STOP_APPLY",
          "PAY_ORDER",
          "UNSUBSCRIBE",
          "TO_PERIOD",
          "TO_RENEW",
          "ORDER_INFO",
          "CHANGE_FLAVOR",
          "CLONE"
        ]
      },
      "job_direction": "up",
      "name": "DRS-3999-lws",
      "net_type": "eip",
      "node_newFramework": false,
      "status": "INCRE_TRANSFER_FAILED",
      "task_type": "FULL_INCR_TRANS"
    },
    {
      "billing_tag": false,
      "create_time": "2020-12-19 16:23:24",
      "db_use_type": "migration",
      "description": "",
      "engine_type": "mysql",
      "id": "140b5236-88ad-43c8-811c-1268453jb101",
      "job_action": {
        "available_actions": [
          "CREATE",
          "START",
          "CHANGE",
          "CHOOSE_OBJECT",
          "PRE_CHECK",
          "CHANGE_MODE",
          "FREE_RESOURCE",
          "MODIFY_DB_CONFIG",
          "API_CONFIGURATION_ACTION"
        ],
        "unavailable_actions": [
          "RETRY",
          "RESET",
          "DELETE",
          "QUERY_PRE_CHECK",
          "SWITCH_OVER",
          "MODIFY_SPECIFICATION_ID",
          "RESET_DB_PWD",
          "MODIFY_CONFIGURATION",
          "PAUSE",
          "JUMP_RETRY",
          "START_INCR",
          "MODIFY_TASK_NUMBER",
          "CONTINUE_JOB",
          "STOP_JOB",
          "CONTINUE_CAPTURE",
          "STOP_CAPTURE",
          "CONTINUE_APPLY",
          "STOP_APPLY",
          "PAY_ORDER",
          "UNSUBSCRIBE",
          "TO_PERIOD",
          "TO_RENEW",
          "ORDER_INFO",
          "CHANGE_FLAVOR",
          "CLONE"
        ]
      },
      "job_direction": "up",
      "name": "DRS-0042",
      "net_type": "eip",
      "node_newFramework": false,
      "status": "CONFIGURATION",
      "task_type": "FULL_INCR_TRANS"
    },
    {
      "billing_tag": false,
      "create_time": "2020-12-18 10:48:11",
      "db_use_type": "migration",
      "description": "",
      "engine_type": "mysql",
      "id": "7f8e6f74-72d2-4ddd-bb8f-6c41397jb101",
      "job_action": {
        "available_actions": [
          "CREATE",
          "DELETE",
          "PRE_CHECK",
          "CHANGE_MODE",
          "MODIFY_DB_CONFIG",
          "CLONE"
        ],
        "unavailable_actions": [
          "FREE_RESOURCE",
          "START",
          "CHANGE",
          "CHOOSE_OBJECT",
          "RETRY",
          "RESET",
          "QUERY_PRE_CHECK",
          "SWITCH_OVER",
          "MODIFY_SPECIFICATION_ID",
          "RESET_DB_PWD",
          "MODIFY_CONFIGURATION",
          "PAUSE",
          "JUMP_RETRY",
          "START_INCR",
          "MODIFY_TASK_NUMBER",
          "CONTINUE_JOB",
          "STOP_JOB",
          "CONTINUE_CAPTURE",
          "STOP_CAPTURE",
          "CONTINUE_APPLY",
          "STOP_APPLY",
          "PAY_ORDER",
          "UNSUBSCRIBE",
          "TO_PERIOD",
          "TO_RENEW",
          "ORDER_INFO",
          "CHANGE_FLAVOR"
        ]
      },
      "job_direction": "non-dbs",
      "name": "DRS-0796",
      "net_type": "eip",
      "node_newFramework": false,
      "status": "RELEASE_RESOURCE_COMPLETE",
      "task_type": "FULL_INCR_TRANS"
    },
    {
      "billing_tag": true,
      "create_time": "2020-12-15 15:43:02",
      "db_use_type": "migration",
      "description": "[using] api test 2\n1. 本接口是用来配置源库/目标库信息的，选表前必须执行\n2. 配置中的任务修改描述信息成功，202 success\n3. 增量迁移中的任务修改描述信息失败，202 failed DRS.M01504\nAnother operation is being performed on the migration task or the migration task is abnormal. Try again later./",
      "engine_type": "mysql",
      "id": "14d88eeb-ee7e-4d30-a46e-a5ec8eajb101",
      "job_action": {
        "available_actions": [
          "CREATE",
          "CHOOSE_OBJECT",
          "PRE_CHECK",
          "CHANGE_MODE",
          "FREE_RESOURCE",
          "MODIFY_DB_CONFIG",
          "RESET_DB_PWD",
          "MODIFY_CONFIGURATION",
          "PAUSE"
        ],
        "unavailable_actions": [
          "START",
          "RETRY",
          "RESET",
          "CHANGE",
          "DELETE",
          "QUERY_PRE_CHECK",
          "SWITCH_OVER",
          "MODIFY_SPECIFICATION_ID",
          "START_INCR",
          "MODIFY_TASK_NUMBER",
          "CONTINUE_JOB",
          "STOP_JOB",
          "CONTINUE_CAPTURE",
          "STOP_CAPTURE",
          "CONTINUE_APPLY",
          "API_CONFIGURATION_ACTION",
          "STOP_APPLY",
          "PAY_ORDER",
          "UNSUBSCRIBE",
          "TO_PERIOD",
          "TO_RENEW",
          "ORDER_INFO",
          "CHANGE_FLAVOR",
          "CLONE"
        ]
      },
      "job_direction": "down",
      "name": "masj-mysql_migration_down-1",
      "net_type": "eip",
      "node_newFramework": false,
      "status": "INCRE_TRANSFER_STARTED",
      "task_type": "FULL_INCR_TRANS"
    },
    {
      "billing_tag": false,
      "create_time": "2020-12-14 21:39:07",
      "db_use_type": "migration",
      "description": "[using] api test 2\n1. 本接口是用来配置源库/目标库信息的，选表前必须执行\n2. 配置中的任务修改描述信息成功，202 success\n3. 增量迁移中的任务修改描述信息失败，202 failed DRS.M01504\nAnother operation is being performed on the migration task or the migration task is abnormal. Try again later./",
      "engine_type": "mysql",
      "id": "d54691d2-f105-434d-a75d-809b017jb101",
      "job_action": {
        "available_actions": [
          "CREATE",
          "START",
          "CHANGE",
          "CHOOSE_OBJECT",
          "PRE_CHECK",
          "CHANGE_MODE",
          "FREE_RESOURCE",
          "MODIFY_DB_CONFIG",
          "API_CONFIGURATION_ACTION"
        ],
        "unavailable_actions": [
          "RETRY",
          "RESET",
          "DELETE",
          "QUERY_PRE_CHECK",
          "SWITCH_OVER",
          "MODIFY_SPECIFICATION_ID",
          "RESET_DB_PWD",
          "MODIFY_CONFIGURATION",
          "PAUSE",
          "JUMP_RETRY",
          "START_INCR",
          "MODIFY_TASK_NUMBER",
          "CONTINUE_JOB",
          "STOP_JOB",
          "CONTINUE_CAPTURE",
          "STOP_CAPTURE",
          "CONTINUE_APPLY",
          "STOP_APPLY",
          "PAY_ORDER",
          "UNSUBSCRIBE",
          "TO_PERIOD",
          "TO_RENEW",
          "ORDER_INFO",
          "CHANGE_FLAVOR",
          "CLONE"
        ]
      },
      "job_direction": "down",
      "name": "masj-2-mysql_migration_down",
      "net_type": "eip",
      "node_newFramework": false,
      "status": "CONFIGURATION",
      "task_type": "FULL_INCR_TRANS"
    }
  ],
  "total_record": 7
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
