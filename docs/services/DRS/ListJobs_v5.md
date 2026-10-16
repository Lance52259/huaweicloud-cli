# ListJobs

查询租户任务列表，可以根据企业项目，引擎类型，网络类型，任务状态，任务名称，任务ID进行查询。

- 云服务：DRS（DRS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/jobs`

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
  --job_type
    required    string    query    **参数解释**：
    
    DRS任务场景类型，用于区分不同的数据复制场景。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - migration：实时迁移
    - sync：实时同步
    - cloudDataGuard：实时灾备
    - replay：流量回放
    
    **默认取值**：
    
    不涉及
  --engine_type
    optional    string    query    **参数解释**：
    
    DRS任务引擎类型，用于按引擎类型过滤查询结果。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - oracle-to-gaussdbv5：Oracle同步到GaussDB分布式版，实时同步场景使用
    - redis-to-gaussredis：Redis迁移到GeminiDB Redis，实时迁移场景使用
    - rediscluster-to-gaussredis：Redis集群迁移到GeminiDB Redis，实时迁移场景使用
    
    **默认取值**：
    
    不涉及
  --enterprise_project_id
    optional    string    query    **参数解释**：
    
    企业项目ID，用于按企业项目过滤查询结果。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    空字符串，表示查询所有企业项目任务
  --instance_ids
    optional    array<string>    query    **参数解释**：
    
    数据库实例ID列表，用于按数据库实例过滤查询结果。
    
    **约束限制**：
    
    - 最多支持10个实例ID。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    null，表示不使用数据库实例ID过滤
  --instance_ip
    optional    string    query    **参数解释**：
    
    DRS绑定的数据库实例IP，用于按数据库实例IP过滤查询结果。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    空字符串，表示不使用DRS绑定数据库IP过滤
  --limit
    optional    integer    query    **参数解释**：
    
    查询返回记录的数量限制，用于分页查询时控制每页返回的数据条数。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  --name
    optional    string    query    **参数解释**：
    
    任务ID或名称，用于按任务ID或名称过滤查询结果。
    
    **约束限制**：
    
    - 支持输入多个任务ID，以逗号分隔，最多10个。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  --net_type
    optional    string    query    **参数解释**：
    
    任务使用的网络类型，用于按网络类型过滤查询结果。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - eip：公网网络
    - vpc：VPC网络，灾备场景不支持选择VPC网络
    - vpn：VPN、专线网络
    
    **默认取值**：
    
    不涉及
  --offset
    optional    integer    query    **参数解释**：
    
    偏移量，表示查询该偏移量后面的记录，用于分页查询。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    0
  --sort_dir
    optional    string    query    **参数解释**：
    
    排序方向，指定返回结果按升序或降序排列。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - desc：降序
    - asc：升序
    
    **默认取值**：
    
    desc
  --sort_key
    optional    string    query    **参数解释**：
    
    返回结果的排序关键字，指定任务列表的排序依据。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - name：按任务名称排序
    - status：按任务状态排序
    - create_time：按创建时间排序
    - net_type：按网络类型排序
    - job_direction：按任务方向排序
    - pay_mode：按付费模式排序
    
    **默认取值**：
    
    create_time
  --status
    optional    string    query    **参数解释**：
    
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
    - FULL_TRANSFER_STARTED：全量开始，灾备场景下为初始化
    - FULL_TRANSFER_FAILED：全量失败，灾备场景下为初始化失败
    - FULL_TRANSFER_COMPLETE：全量完成，灾备场景下为初始化完成
    - INCRE_TRANSFER_STARTED：增量开始，灾备场景下为灾备中
    - INCRE_TRANSFER_FAILED：增量失败，灾备场景下为灾备异常
    - RELEASE_RESOURCE_STARTED：结束任务中
    - RELEASE_RESOURCE_FAILED：结束任务失败
    - RELEASE_RESOURCE_COMPLETE：已结束
    - CHANGE_JOB_STARTED：任务变更中
    - CHANGE_JOB_FAILED：任务变更失败
    - CHILD_TRANSFER_STARTING：子任务启动中
    - CHILD_TRANSFER_STARTED：子任务迁移中
    - CHILD_TRANSFER_COMPLETE：子任务迁移完成
    - CHILD_TRANSFER_FAILED：子任务迁移失败
    - RELEASE_CHILD_TRANSFER_STARTED：子任务结束中
    - RELEASE_CHILD_TRANSFER_COMPLETE：子任务已结束
    
    **默认取值**：
    
    不涉及
```

## 请求示例

1. 执行 `hcloud DRS ListJobs/v5 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DRS ListJobs/v5 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "engine_type": "value",
    "enterprise_project_id": "value",
    "instance_ids": [
      "value1"
    ],
    "instance_ip": "value",
    "job_type": "value",
    "limit": 1,
    "name": "value",
    "net_type": "value",
    "offset": 1,
    "sort_dir": "value",
    "sort_key": "value",
    "status": "value"
  }
}
```

```bash
hcloud DRS ListJobs/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    **参数解释**：
    
    列表中的项目总数，与分页无关。表示满足查询条件的记录总数量，用于分页计算。
    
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
    
    任务名称，用于标识数据复制任务。
    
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
    - FULL_TRANSFER_STARTED：全量开始，灾备场景下为初始化
    - FULL_TRANSFER_FAILED：全量失败，灾备场景下为初始化失败
    - FULL_TRANSFER_COMPLETE：全量完成，灾备场景下为初始化完成
    - INCRE_TRANSFER_STARTED：增量开始，灾备场景下为灾备中
    - INCRE_TRANSFER_FAILED：增量失败，灾备场景下为灾备异常
    - RELEASE_RESOURCE_STARTED：结束任务中
    - RELEASE_RESOURCE_FAILED：结束任务失败
    - RELEASE_RESOURCE_COMPLETE：已结束
    - CHANGE_JOB_STARTED：任务变更中
    - CHANGE_JOB_FAILED：任务变更失败
    - CHILD_TRANSFER_STARTING：子任务启动中
    - CHILD_TRANSFER_STARTED：子任务迁移中
    - CHILD_TRANSFER_COMPLETE：子任务迁移完成
    - CHILD_TRANSFER_FAILED：子任务迁移失败
    - RELEASE_CHILD_TRANSFER_STARTED：子任务结束中
    - RELEASE_CHILD_TRANSFER_COMPLETE：子任务已结束
    
    **默认取值**：
    
    不涉及
  jobs.[N].description
    string    **参数解释**：
    
    任务的描述信息。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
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
  jobs.[N].engine_type
    string    **参数解释**：
    
    DRS任务引擎类型。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - oracle-to-gaussdbv5：Oracle同步到GaussDB分布式版，实时同步场景使用
    - redis-to-gaussredis：Redis迁移到GeminiDB Redis，实时迁移场景使用
    - rediscluster-to-gaussredis：Redis集群迁移到GeminiDB Redis，实时迁移场景使用
    
    **默认取值**：
    
    不涉及
  jobs.[N].net_type
    string    **参数解释**：
    
    任务使用的网络类型。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - eip：公网网络
    - vpc：VPC网络，灾备场景不支持选择VPC网络
    - vpn：VPN、专线网络
    
    **默认取值**：
    
    不涉及
  jobs.[N].charging_mode
    string    **参数解释**：
    
    任务的计费模式，指定数据复制任务的付费方式。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - period：包周期
    - on_demand：按需
    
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
    - non-dbs：自建
    
    **默认取值**：
    
    不涉及
  jobs.[N].job_type
    string    **参数解释**：
    
    DRS任务场景类型，用于区分不同的数据复制场景。
    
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
  jobs.[N].enterprise_project_id
    string    **参数解释**：
    
    企业项目ID，用于按企业项目过滤查询结果。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  jobs.[N].job_mode
    string    **参数解释**：
    
    任务模式，指定数据复制任务的执行组织方式。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - single：单任务
    - sync_child：同步子任务
    - multi_to_single：多对一任务
    
    **默认取值**：
    
    不涉及
  jobs.[N].job_mode_role
    string    **参数解释**：
    
    任务角色，指定数据复制任务在多任务场景中的角色。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - parent：父任务
    - child：子任务
    - master：主任务
    - slave：备任务
    
    **默认取值**：
    
    不涉及
  jobs.[N].is_multi_az
    boolean    **参数解释**：
    
    标识任务是否为跨可用区（AZ）部署的主备任务。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - true：跨AZ主备任务
    - false：非跨AZ任务
    
    **默认取值**：
    
    不涉及
  jobs.[N].node_role
    string    **参数解释**：
    
    任务节点角色，标识任务在集群部署中的角色。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  jobs.[N].node_new_framework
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
    - CHOOSE_OBJECT：选择对象，任务增量中再编辑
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
    - CONTINUE_CAPTURE：启动抓取
    - STOP_CAPTURE：停止抓取
    - CONTINUE_APPLY：启动回放
    - STOP_APPLY：停止回放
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
    - CHOOSE_OBJECT：选择对象，任务增量中再编辑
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
    - CONTINUE_CAPTURE：启动抓取
    - STOP_CAPTURE：停止抓取
    - CONTINUE_APPLY：启动回放
    - STOP_APPLY：停止回放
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
    
    - API_CONFIGURATION_ACTION：OPEN API配置中的任务能调用
    - CHANGE：修改任务
    - CHANGE_MODE：修改任务模式
    - CHOOSE_OBJECT：选择对象
    - CLONE：克隆任务
    - CONTINUE_APPLY：启动回放，Oracle同步到GaussDB分布式适用
    - CONTINUE_CAPTURE：启动抓取，Oracle同步到GaussDB分布式适用
    - CONTINUE_JOB：启动失败或者停止的任务，Oracle同步到GaussDB分布式适用
    - CREATE：创建任务
    - DELETE：删除任务
    - FREE_RESOURCE：释放资源
    - JUMP_RETRY：跳跃续传任务
    - MODIFY_CONFIGURATION：修改任务配置
    - MODIFY_DB_CONFIG：修改数据库配置
    - MODIFY_TASK_NUMBER：修改线程数配置
    - NODE_FLAVOR_MODIFY：规格变更
    - ORDER_INFO：订单详情
    - PAUSE：暂停任务
    - PAY_ORDER：包年/包月支付订单
    - PRE_CHECK：预检查
    - QUERY_PRE_CHECK：查询预检查结果
    - RESET：重置任务
    - RESET_DB_PWD：重置数据库密码（源库、目标库）
    - RETRY：重试任务
    - START：启动任务
    - START_INCR：启动增量任务
    - STOP_APPLY：停止回放，Oracle同步到GaussDB分布式适用
    - STOP_CAPTURE：停止抓取，Oracle同步到GaussDB分布式适用
    - STOP_JOB：停止任务，Oracle同步到GaussDB分布式适用
    - SWITCH_OVER：灾备倒换
    - TO_PERIOD：转包年/包月任务
    - TO_RENEW：包年/包月任务续费
    - UNSUBSCRIBE：包年/包月任务退订
    
    **默认取值**：
    
    不涉及
  jobs.[N].children.[N].id
    string    任务ID。
  jobs.[N].children.[N].name
    string    **参数解释**：
    
    任务名称，用于标识数据复制任务。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  jobs.[N].children.[N].status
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
    - FULL_TRANSFER_STARTED：全量开始，灾备场景下为初始化
    - FULL_TRANSFER_FAILED：全量失败，灾备场景下为初始化失败
    - FULL_TRANSFER_COMPLETE：全量完成，灾备场景下为初始化完成
    - INCRE_TRANSFER_STARTED：增量开始，灾备场景下为灾备中
    - INCRE_TRANSFER_FAILED：增量失败，灾备场景下为灾备异常
    - RELEASE_RESOURCE_STARTED：结束任务中
    - RELEASE_RESOURCE_FAILED：结束任务失败
    - RELEASE_RESOURCE_COMPLETE：已结束
    - CHANGE_JOB_STARTED：任务变更中
    - CHANGE_JOB_FAILED：任务变更失败
    - CHILD_TRANSFER_STARTING：子任务启动中
    - CHILD_TRANSFER_STARTED：子任务迁移中
    - CHILD_TRANSFER_COMPLETE：子任务迁移完成
    - CHILD_TRANSFER_FAILED：子任务迁移失败
    - RELEASE_CHILD_TRANSFER_STARTED：子任务结束中
    - RELEASE_CHILD_TRANSFER_COMPLETE：子任务已结束
    
    **默认取值**：
    
    不涉及
  jobs.[N].children.[N].description
    string    **参数解释**：
    
    任务的描述信息。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  jobs.[N].children.[N].create_time
    string    任务创建时间。
  jobs.[N].children.[N].engine_type
    string    **参数解释**：
    
    DRS任务引擎类型。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - oracle-to-gaussdbv5：Oracle同步到GaussDB分布式版，实时同步场景使用
    - redis-to-gaussredis：Redis迁移到GeminiDB Redis，实时迁移场景使用
    - rediscluster-to-gaussredis：Redis集群迁移到GeminiDB Redis，实时迁移场景使用
    
    **默认取值**：
    
    不涉及
  jobs.[N].children.[N].net_type
    string    **参数解释**：
    
    任务使用的网络类型。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - eip：公网网络
    - vpc：VPC网络，灾备场景不支持选择VPC网络
    - vpn：VPN、专线网络
    
    **默认取值**：
    
    不涉及
  jobs.[N].children.[N].charging_mode
    string    **参数解释**：
    
    任务的计费模式，指定数据复制任务的付费方式。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - period：包周期
    - on_demand：按需
    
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
  jobs.[N].children.[N].job_direction
    string    **参数解释**：
    
    任务的迁移方向。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - up：入云，灾备场景时对应本云为备
    - down：出云，灾备场景时对应本云为主
    - non-dbs：自建
    
    **默认取值**：
    
    不涉及
  jobs.[N].children.[N].job_type
    string    **参数解释**：
    
    DRS任务场景类型，用于区分不同的数据复制场景。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - migration：实时迁移
    - sync：实时同步
    - cloudDataGuard：实时灾备
    
    **默认取值**：
    
    不涉及
  jobs.[N].children.[N].task_type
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
  jobs.[N].children.[N].enterprise_project_id
    string    **参数解释**：
    
    企业项目ID，用于按企业项目过滤查询结果。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  jobs.[N].children.[N].job_mode
    string    **参数解释**：
    
    任务模式，指定数据复制任务的执行组织方式。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - single：单任务
    - sync_child：同步子任务
    - multi_to_single：多对一任务
    
    **默认取值**：
    
    不涉及
  jobs.[N].children.[N].job_mode_role
    string    **参数解释**：
    
    任务角色，指定数据复制任务在多任务场景中的角色。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - parent：父任务
    - child：子任务
    - master：主任务
    - slave：备任务
    
    **默认取值**：
    
    不涉及
  jobs.[N].children.[N].is_multi_az
    boolean    **参数解释**：
    
    标识任务是否为跨可用区（AZ）部署的主备任务。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - true：跨AZ主备任务
    - false：非跨AZ任务
    
    **默认取值**：
    
    不涉及
  jobs.[N].children.[N].node_role
    string    **参数解释**：
    
    任务节点角色，标识任务在集群部署中的角色。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  jobs.[N].children.[N].node_new_framework
    boolean    **参数解释**：
    
    标识任务是否使用新框架执行。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - true：使用新框架
    - false：使用旧框架
    
    **默认取值**：
    
    不涉及
  jobs.[N].children.[N].job_action.available_actions.[N]
    array<string>    **参数解释**：
    
    任务当前可执行的操作命令集合，表示该任务当前允许进行的操作。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - CREATE：创建任务
    - CHOOSE_OBJECT：选择对象，任务增量中再编辑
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
    - CONTINUE_CAPTURE：启动抓取
    - STOP_CAPTURE：停止抓取
    - CONTINUE_APPLY：启动回放
    - STOP_APPLY：停止回放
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
    - CHOOSE_OBJECT：选择对象，任务增量中再编辑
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
    - CONTINUE_CAPTURE：启动抓取
    - STOP_CAPTURE：停止抓取
    - CONTINUE_APPLY：启动回放
    - STOP_APPLY：停止回放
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
    
    - API_CONFIGURATION_ACTION：OPEN API配置中的任务能调用
    - CHANGE：修改任务
    - CHANGE_MODE：修改任务模式
    - CHOOSE_OBJECT：选择对象
    - CLONE：克隆任务
    - CONTINUE_APPLY：启动回放，Oracle同步到GaussDB分布式适用
    - CONTINUE_CAPTURE：启动抓取，Oracle同步到GaussDB分布式适用
    - CONTINUE_JOB：启动失败或者停止的任务，Oracle同步到GaussDB分布式适用
    - CREATE：创建任务
    - DELETE：删除任务
    - FREE_RESOURCE：释放资源
    - JUMP_RETRY：跳跃续传任务
    - MODIFY_CONFIGURATION：修改任务配置
    - MODIFY_DB_CONFIG：修改数据库配置
    - MODIFY_TASK_NUMBER：修改线程数配置
    - NODE_FLAVOR_MODIFY：规格变更
    - ORDER_INFO：订单详情
    - PAUSE：暂停任务
    - PAY_ORDER：包年/包月支付订单
    - PRE_CHECK：预检查
    - QUERY_PRE_CHECK：查询预检查结果
    - RESET：重置任务
    - RESET_DB_PWD：重置数据库密码（源库、目标库）
    - RETRY：重试任务
    - START：启动任务
    - START_INCR：启动增量任务
    - STOP_APPLY：停止回放，Oracle同步到GaussDB分布式适用
    - STOP_CAPTURE：停止抓取，Oracle同步到GaussDB分布式适用
    - STOP_JOB：停止任务，Oracle同步到GaussDB分布式适用
    - SWITCH_OVER：灾备倒换
    - TO_PERIOD：转包年/包月任务
    - TO_RENEW：包年/包月任务续费
    - UNSUBSCRIBE：包年/包月任务退订
    
    **默认取值**：
    
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "jobs": [
    {
      "create_time": "2022-11-07T16:15:18Z",
      "engine_type": "oracle-to-gaussdbv5",
      "id": "c7debc9c-8e09-4a5d-8dd6-cc44f78jb20r",
      "job_action": {
        "available_actions": [
          "FREE_RESOURCE",
          "PRE_CHECK",
          "MODIFY_CONFIGURATION",
          "CHANGE"
        ],
        "current_action": null,
        "unavailable_actions": [
          "CREATE",
          "START",
          "CHOOSE_OBJECT",
          "RETRY",
          "RESET",
          "DELETE",
          "QUERY_PRE_CHECK",
          "CHANGE_MODE",
          "MODIFY_DB_CONFIG",
          "SWITCH_OVER",
          "RESET_DB_PWD",
          "PAUSE",
          "JUMP_RETRY",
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
          "CLONE"
        ]
      },
      "job_direction": "up",
      "name": "DRS-1234",
      "status": "CONFIGURATION",
      "task_type": "FULL_INCR_TRANS"
    }
  ],
  "total_count": 1
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DRS.10000001",
  "error_msg": "Failed."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
