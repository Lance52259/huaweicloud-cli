# ShowResDatasource

查询指定数据源的详情信息。

- 云服务：RES（RES）
- 接口版本：v1
- 请求方式：`GET /v2.0/{{project_id}}/workspaces/{{workspace_id}}/data-sources/{{datasource_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --datasource_id
    required    string    path    数据源id。
  --workspace_id
    required    string    path    工作空间id。
```

## 请求示例

```bash
hcloud RES ShowResDatasource --cli-profile=profileName --project_id=value --datasource_id=value --workspace_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  datasource.datasource_id
    string    数据源id。
  datasource.datasource_name
    string    名称。
  datasource.status
    string    状态。
  datasource.structure
    string    结构。
  datasource.workspace_id
    string    工作空间编号。
  datasource.data_config.offline.user_url
    string    用户数据url。
  datasource.data_config.offline.item_url
    string    物品数据url。
  datasource.data_config.offline.behavior_url
    string    行为数据url。
  datasource.data_config.nearline.item_topic.name
    string    名称。
  datasource.data_config.nearline.item_topic.id
    string    id。
  datasource.data_config.nearline.user_topic.name
    string    名称。
  datasource.data_config.nearline.user_topic.id
    string    id。
  datasource.data_config.nearline.behavior_topic.name
    string    名称。
  datasource.data_config.nearline.behavior_topic.id
    string    id。
  datasource.specs_config.offline
    string    离线计算规格。
  datasource.specs_config.nearline
    string    实时计算规格。
  datasource.specs_config.rank
    string    深度学习计算规格。
  datasource.specs_config.online_tps
    integer    在线服务最大并发数。
  datasource.created_at
    integer    创建时间。
  datasource.update_at
    integer    更新时间。
  jobs.[N].category
    string    类别。
  jobs.[N].config_info
    string    配置信息。
  jobs.[N].description
    string    描述。
  jobs.[N].job_id
    string    作业id。
  jobs.[N].job_name
    string    作业名称。
  jobs.[N].job_type
    string    作业类型。
  jobs.[N].next_schedule_time
    integer    下次调度时间。
  jobs.[N].platform
    string    平台。
  jobs.[N].resource_id
    string    资源id。
  jobs.[N].schedule
    string    调度参数。
  jobs.[N].status
    string    状态。
  jobs.[N].workspace_id
    string    工作空间id。
  jobs.[N].job_config.nearline_recall_param.time_limit
    boolean    时间过滤。
  jobs.[N].job_config.nearline_recall_param.timeFeature
    string    时间特征。
  jobs.[N].job_config.nearline_recall_param.retainDays
    integer    保留期(天)。
  jobs.[N].job_config.nearline_recall_param.recall_fileds.[N].name
    string    字段名称。
  jobs.[N].job_config.nearline_recall_param.recall_fileds.[N].value
    integer    使用字段值的个数。
  jobs.[N].job_config.nearline_recall_param.itemCF_job_name
    string    物品协同过滤作业名称。
  jobs.[N].job_config.max_recommended_num
    integer    最大候选集个数（所有召回作业需提供此参数）。
  jobs.[N].job_config.match_feature_pairs.[N].user_feature_name
    string    用户特征。
  jobs.[N].job_config.match_feature_pairs.[N].item_feature_name
    string    物品特征。
  jobs.[N].job_config.match_feature_pairs.[N].weight
    number    权重。
  jobs.[N].job_config.match_feature_pairs.[N].match_count
    boolean    匹配个数度量。
  jobs.[N].job_config.striping.nearest_neighborhood
    integer    最近领域个数。
  jobs.[N].job_config.striping.band
    integer    相似程度。
  jobs.[N].job_config.striping.row
    integer    相似距离。
  jobs.[N].job_config.match_type
    string    匹配类型（属性匹配召回作业需提供此参数）：
    - UI，基于用户推荐物品
    - UU，基于用户推荐用户
    - II，基于物品推荐物品
    - IU，基于物品推荐用户
  jobs.[N].job_config.matrix_factorization.implicit_vector_rank
    integer    隐向量维度。
  jobs.[N].job_config.matrix_factorization.regular_param
    number    优化正则化系数。
  jobs.[N].job_config.matrix_factorization.max_iterator_num
    integer    迭代次数。
  jobs.[N].job_config.behavior_frequencys.[N].behavior_type
    string    行为类型：
    - view，曝光
    - click，点击
    - collect，收藏
    - uncollect，取消收藏
    - search_click，搜索后点击
    - comment，评论
    - share，分享
    - like，点赞
    - dislike，点衰
    - grade，评分
    - consume，消费
    - use，观看视频/听音乐/阅读
    - download，下载
    - tip，打赏
    - subscribe，关注
  jobs.[N].job_config.behavior_frequencys.[N].lower_limit
    integer    最小次数。
  jobs.[N].job_config.behavior_frequencys.[N].upper_limit
    integer    最大次数。
  jobs.[N].job_config.behavior_frequencys.[N].time_interval
    integer    时间区间。
  jobs.[N].job_config.file_path
    string    文件路径（人工配置候选集作业需要提供此参数）。
  jobs.[N].job_config.ucb_param.alpha
    number    折中参数。
  jobs.[N].job_config.ucb_param.min_used_num
    integer    最小行为次数。
  jobs.[N].job_config.behavior_gravity.weaken_factor
    number    衰减因子。
  jobs.[N].job_config.behavior_gravity.view_type
    string    行为次数统计方法：
    - pv，访问量
    - uv，独立访客
  jobs.[N].job_config.behavior_gravity.algo_type
    string    算法类型:
    - normal，通用
    - time，时间
  jobs.[N].job_config.category.user_meta_list.[N]
    array<string>    用户特征。
  jobs.[N].job_config.category.item_meta_list.[N]
    array<string>    物品特征。
  jobs.[N].job_config.behavior_logic
    string    行为逻辑过滤（历史行为过滤作业需提供此参数）：
    - AND，同时满足则过滤
    - OR， 满足一个则过滤
  jobs.[N].job_config.features_engineering.user_features.[N].attr.name
    string    名称。
  jobs.[N].job_config.features_engineering.user_features.[N].attr.data_type
    string    数据类型。
  jobs.[N].job_config.features_engineering.user_features.[N].attr.other_uses.[N]
    array<string>    其他用途。
  jobs.[N].job_config.features_engineering.user_features.[N].discrete_method
    string    离散方法：
    - equal_distance_discrete，等距离散
    - user_define_discrete，自定义离散
    - normalize，归一化
    - null，不离散
  jobs.[N].job_config.features_engineering.user_features.[N].params
    object    具体处理参数。
  jobs.[N].job_config.features_engineering.item_features.[N].attr.name
    string    名称。
  jobs.[N].job_config.features_engineering.item_features.[N].attr.data_type
    string    数据类型。
  jobs.[N].job_config.features_engineering.item_features.[N].attr.other_uses.[N]
    array<string>    其他用途。
  jobs.[N].job_config.features_engineering.item_features.[N].discrete_method
    string    离散方法：
    - equal_distance_discrete，等距离散
    - user_define_discrete，自定义离散
    - normalize，归一化
    - null，不离散
  jobs.[N].job_config.features_engineering.item_features.[N].params
    object    具体处理参数。
  jobs.[N].job_config.features_engineering.rank_etl_filter.filter_type
    string    行为去重方式：
    - abs_weight，权重绝对值
    - date，日期
  jobs.[N].job_config.features_engineering.rank_etl_filter.time_type
    string    时间类型：
    - day，天
    - week，周
    - month，月
  jobs.[N].job_config.features_engineering.rank_etl_filter.is_monday_first
    boolean    周一是否是第一天。
  jobs.[N].job_config.sample_param.divide_type
    string    训练集测试集划分方式：
    - TIME，时间比例
    - RAMDOM，个数比例
  jobs.[N].job_config.sample_param.train_rate
    number    训练数据占比。
  jobs.[N].job_config.sample_param.test_rate
    number    测试数据占比。
  jobs.[N].job_config.deep_learning_parameters.initial_parameters.initial_method
    string    初始化方法。
  jobs.[N].job_config.deep_learning_parameters.initial_parameters.mean_value
    number    平均值。
  jobs.[N].job_config.deep_learning_parameters.initial_parameters.standard_deviation
    number    标准差。
  jobs.[N].job_config.deep_learning_parameters.initial_parameters.min_value
    number    最小值。
  jobs.[N].job_config.deep_learning_parameters.initial_parameters.max_value
    number    最大值。
  jobs.[N].job_config.deep_learning_parameters.optimize_parameters.type
    string    优化器类型。
  jobs.[N].job_config.deep_learning_parameters.optimize_parameters.learning_rate
    number    学习率。
  jobs.[N].job_config.deep_learning_parameters.optimize_parameters.initial_accumulator_value
    number    初始梯度累加和。
  jobs.[N].job_config.deep_learning_parameters.optimize_parameters.lambda1
    number    L1正则项系数。
  jobs.[N].job_config.deep_learning_parameters.optimize_parameters.lambda2
    number    L2正则项系数。
  jobs.[N].job_config.deep_learning_parameters.optimize_parameters.epsilon
    number    数值稳定常量。
  jobs.[N].job_config.deep_learning_parameters.optimize_parameters.decay_rate
    number    衰减因子。
  jobs.[N].job_config.deep_learning_parameters.optimize_parameters.decay_steps
    number    衰减步长。
  jobs.[N].job_config.deep_learning_parameters.regular_parameters.l2_regularization
    number    L2正则项系数。
  jobs.[N].job_config.deep_learning_parameters.regular_parameters.regular_loss_compute_mode
    string    正则损失计算方式。
  jobs.[N].job_config.deep_learning_parameters.regular_parameters.embed_l2_regularization
    number    隐向量层L2正则化系数。
  jobs.[N].job_config.deep_learning_parameters.regular_parameters.wide_l2_regularization
    number    wide部分L2正则化系数。
  jobs.[N].job_config.deep_learning_parameters.regular_parameters.structure_l2_regularization
    number    结构化部分L2正则化系数。
  jobs.[N].job_config.deep_learning_parameters.max_iterations
    integer    最大迭代轮数。
  jobs.[N].job_config.deep_learning_parameters.early_stop_iterations
    integer    提前终止训练轮数。
  jobs.[N].job_config.deep_learning_parameters.batch_size
    integer    批量大小。
  jobs.[N].job_config.deep_learning_parameters.dataset_split_parts
    integer    训练数据集切分数量。
  jobs.[N].job_config.deep_learning_parameters.restart_train
    boolean    重新训练。
  jobs.[N].job_config.algorithm_specify_parameters.latent_vector_length
    integer    隐向量长度(DEEPFM需要提供此参数)。
  jobs.[N].job_config.algorithm_specify_parameters.architecture.[N]
    array<integer>    神经网络结构(DEEPFM需要提供此参数)。
  jobs.[N].job_config.algorithm_specify_parameters.active_function
    string    激活函数(DEEPFM需要提供此参数,AutoGroup需要提供此参数)。
  jobs.[N].job_config.algorithm_specify_parameters.value_keep_probability
    number    神经元值保留概率(DEEPFM需要提供此参数,AutoGroup需要提供此参数)。
  jobs.[N].job_config.algorithm_specify_parameters.embed_size.[N]
    array<integer>    各阶隐向量长度(AutoGroup需要提供此参数)。
  jobs.[N].job_config.algorithm_specify_parameters.mlp_architecture.[N]
    array<integer>    神经网络结构(AutoGroup需要提供此参数)。
  jobs.[N].job_config.algorithm_specify_parameters.max_order
    integer    最大交互阶数(AutoGroup需要提供此参数)。
  jobs.[N].job_config.algorithm_specify_parameters.hash_sizes.[N]
    array<integer>    哈希长度(AutoGroup需要提供此参数)。
  jobs.[N].job_config.algorithm_specify_parameters.hash_compensation.[N]
    array<number>    特征交互层惩罚项系数(AutoGroup需要提供此参数)。
  jobs.[N].job_config.algorithm_specify_parameters.use_wide_part
    boolean    使用线性部分(AutoGroup需要提供此参数)。
  jobs.[N].job_config.algorithm_specify_parameters.structure_optimizer.type
    string    优化器类型。
  jobs.[N].job_config.algorithm_specify_parameters.structure_optimizer.learning_rate
    number    学习率。
  jobs.[N].job_config.algorithm_specify_parameters.structure_optimizer.initial_accumulator_value
    number    初始梯度累加和。
  jobs.[N].job_config.algorithm_specify_parameters.structure_optimizer.lambda1
    number    L1正则项系数。
  jobs.[N].job_config.algorithm_specify_parameters.structure_optimizer.lambda2
    number    L2正则项系数。
  jobs.[N].job_config.algorithm_specify_parameters.structure_optimizer.epsilon
    number    数值稳定常量。
  jobs.[N].job_config.algorithm_specify_parameters.structure_optimizer.decay_rate
    number    衰减因子。
  jobs.[N].job_config.algorithm_specify_parameters.structure_optimizer.decay_steps
    number    衰减步长。
  jobs.[N].job_config.algorithm_specify_parameters.merge_multi_hot
    boolean    融合多值特征(AutoGroup需要提供此参数)。
  jobs.[N].job_config.algorithm_specify_parameters.fix_structure
    boolean    固定哈希结构(AutoGroup需要提供此参数)。
  jobs.[N].job_config.load_widetable
    boolean    导入宽表（离线数据导入作业需要提供此参数）。
  jobs.[N].job_config.load_profile
    boolean    导入画像（离线数据导入作业需要提供此参数）。
  jobs.[N].job_config.save_mode
    string    保留已有宽表（离线数据导入作业需要提供此参数）：
    - append，是
    - new，否
    - overwirte，覆盖
  jobs.[N].job_config.indicators.[N].indicator_name
    string    指标名称：
    - clickPVRate，点击PV率
    - clickUVRate，点击UV率
    - customize，自定义
  jobs.[N].job_config.indicators.[N].indicator_params.customize_parameter.alias
    string    别名。
  jobs.[N].job_config.indicators.[N].indicator_params.customize_parameter.behavior_type
    string    行为类型。
  jobs.[N].job_config.indicators.[N].indicator_params.customize_parameter.threshold
    number    阈值。
  jobs.[N].job_config.indicators.[N].indicator_params.customize_parameter.deduplication
    string    去重。
  jobs.[N].job_config.indicators.[N].indicator_params.customize_formula.alias
    string    别名。
  jobs.[N].job_config.indicators.[N].indicator_params.customize_formula.formula
    string    公式。
  jobs.[N].job_config.offline_rank_job_name
    string    离线排序作业名称（在线训练任务需要提供此参数）。
  jobs.[N].job_config.update_interval
    integer    更新周期（在线训练任务需要提供此参数）。
  jobs.[N].job_config.optimizer.type
    string    优化器类型。
  jobs.[N].job_config.optimizer.learning_rate
    number    学习率。
  jobs.[N].job_config.optimizer.initial_accumulator_value
    number    初始梯度累加和。
  jobs.[N].job_config.optimizer.lambda1
    number    L1正则项系数。
  jobs.[N].job_config.optimizer.lambda2
    number    L2正则项系数。
  jobs.[N].job_config.optimizer.epsilon
    number    数值稳定常量。
  jobs.[N].job_config.optimizer.decay_rate
    number    衰减因子。
  jobs.[N].job_config.optimizer.decay_steps
    number    衰减步长。
  jobs.[N].job_config.flows.flow_id
    string    流程id。
  jobs.[N].job_config.flows.attr_pair_rules_filter.[N].attr_pairs.[N].party_a
    string    被推荐对象的属性名。
  jobs.[N].job_config.flows.attr_pair_rules_filter.[N].attr_pairs.[N].party_b
    string    被推荐对象的属性名。
  jobs.[N].job_config.flows.attr_pair_rules_reserve.[N].attr_pairs.[N].party_a
    string    被推荐对象的属性名。
  jobs.[N].job_config.flows.attr_pair_rules_reserve.[N].attr_pairs.[N].party_b
    string    被推荐对象的属性名。
  jobs.[N].job_config.flows.deduplication_list.[N].attributes.[N]
    array<string>    属性。
  jobs.[N].job_config.flows.attribute_info.rank_feature_pairs.[N].feature_name_a
    string    待推荐对象的属性。
  jobs.[N].job_config.flows.attribute_info.rank_feature_pairs.[N].feature_name_b
    string    被推荐对象的属性。
  jobs.[N].job_config.flows.attribute_info.rank_feature_pairs.[N].weight
    number    权重。
  jobs.[N].job_config.flows.attribute_info.numerical_attrs.[N].name
    string    特征名。
  jobs.[N].job_config.flows.attribute_info.numerical_attrs.[N].weight
    number    权重。
  jobs.[N].job_config.flows.attribute_info.num_statistics_type
    string    统计方式：
    - ORDER，顺序
    - ABS，绝对值
  jobs.[N].job_config.flows.bloom_filter_conf.behaviors.[N]
    array<string>    待过滤行为类型。
  jobs.[N].job_config.flows.bloom_filter_conf.interval
    integer    过滤时间。
  jobs.[N].job_config.flows.group_attr
    string    分组打散属性。
  jobs.[N].job_config.flows.pre_deal
    boolean    在排序前去重。
  jobs.[N].job_config.flows.rank_setting
    string    排序配置信息。
  jobs.[N].job_config.flows.rules.table_name
    string    候选集表名。
  jobs.[N].job_config.flows.rules.rule_ratio
    integer    规则占比。
  jobs.[N].job_config.flows.rules.priority
    integer    优先级。
  jobs.[N].job_config.flows.filter_sets.[N]
    array<string>    过滤配置信息。
  jobs.[N].job_config.flows.attr_value_rules_filter.[N].attr_values_a.[N].name
    string    属性名称。
  jobs.[N].job_config.flows.attr_value_rules_filter.[N].attr_values_a.[N].value
    string    属性值。
  jobs.[N].job_config.flows.attr_value_rules_filter.[N].attr_values_b.[N].name
    string    属性名称。
  jobs.[N].job_config.flows.attr_value_rules_filter.[N].attr_values_b.[N].value
    string    属性值。
  jobs.[N].job_config.flows.attr_value_rules_reserve.[N].attr_values_a.[N].name
    string    属性名称。
  jobs.[N].job_config.flows.attr_value_rules_reserve.[N].attr_values_a.[N].value
    string    属性值。
  jobs.[N].job_config.flows.attr_value_rules_reserve.[N].attr_values_b.[N].name
    string    属性名称。
  jobs.[N].job_config.flows.attr_value_rules_reserve.[N].attr_values_b.[N].value
    string    属性值。
  jobs.[N].job_config.flows.ctr_job
    string    排序作业（使用点击率预估时需要提供此参数）。
  jobs.[N].job_config.flows.ratio
    integer    流量占比。
  jobs.[N].job_config.flows.toppings.[N]
    array<string>    需要置顶的候选集列表。
  is_success
    boolean    是否成功。
  message
    string    返回消息（请求成功时，不返回此字段）。
  error_code
    string    错误码（请求成功时，不返回此字段）。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "datasource": {
    "created_at": 1587953962684,
    "data_config": {
      "nearline": {},
      "offline": {
        "behavior_url": "\u003cOBS path for storing behavior data\u003e",
        "item_url": "\u003cOBS path for storing item data\u003e",
        "user_url": "\u003cOBS path for storing user data\u003e"
      }
    },
    "datasource_id": "aa6d657026de42a2927a50400ae69a4b",
    "datasource_name": "test-cyz",
    "specs_config": {
      "offline": "4CU"
    },
    "status": "Succeed",
    "structure": "{\"user_attrs\":[{\"name\":\"age\",\"data_type\":\"long\"},{\"name\":\"extend_float\",\"data_type\":\"float\"},{\"name\":\"extend_long\",\"data_type\":\"long\"},{\"name\":\"extend_strArray\",\"data_type\":\"strArray\"},{\"name\":\"extend_string\",\"data_type\":\"string\"},{\"name\":\"gender\",\"data_type\":\"string\"},{\"name\":\"location\",\"data_type\":\"location\"},{\"name\":\"tags\",\"data_type\":\"strArray\"},{\"name\":\"userId\",\"data_type\":\"string\"}],\"item_attrs\":[{\"name\":\"author\",\"data_type\":\"strArray\"},{\"name\":\"category\",\"data_type\":\"string\"},{\"name\":\"expireTime\",\"data_type\":\"long\"},{\"name\":\"extend_float\",\"data_type\":\"float\"},{\"name\":\"extend_long\",\"data_type\":\"long\"},{\"name\":\"extend_strArray\",\"data_type\":\"strArray\"},{\"name\":\"extend_string\",\"data_type\":\"string\"},{\"name\":\"itemId\",\"data_type\":\"string\"},{\"name\":\"itemType\",\"data_type\":\"string\"},{\"name\":\"location\",\"data_type\":\"location\"},{\"name\":\"publishTime\",\"data_type\":\"long\"},{\"name\":\"score\",\"data_type\":\"long\"},{\"name\":\"status\",\"data_type\":\"long\"},{\"name\":\"tags\",\"data_type\":\"strArray\"}],\"behaviors\":{\"positive_behaviors\":[{\"behavior_type\":\"click\",\"weight\":0.3},{\"behavior_type\":\"like\",\"weight\":0.8}],\"negative_behaviors\":[{\"behavior_type\":\"view\",\"weight\":0.1},{\"behavior_type\":\"dislike\",\"weight\":0.8}]}}",
    "update_at": 1587953962684,
    "workspace_id": "06a7c49afc00d4972ff1c0113d8c49ba"
  },
  "is_success": true,
  "jobs": [
    {
      "category": "DATASOURCE",
      "job_config": {
        "load_profile": true,
        "load_widetable": true,
        "save_mode": "new"
      },
      "job_id": "3ccd65777a72477ca3c819adfd8db94e",
      "job_name": "res-data-import",
      "job_type": "DataImport",
      "platform": "OFFLINE",
      "resource_id": "aa6d657026de42a2927a50400ae69a4b",
      "status": "Succeed",
      "workspace_id": "06a7c49afc00d4972ff1c0113d8c49ba"
    },
    {
      "category": "DATASOURCE",
      "job_config": {},
      "job_id": "a02af2280fae4c2189e141679c6bc91f",
      "job_name": "res-data-exploration",
      "job_type": "DataExploration",
      "platform": "OFFLINE",
      "resource_id": "aa6d657026de42a2927a50400ae69a4b",
      "status": "Succeed",
      "workspace_id": "06a7c49afc00d4972ff1c0113d8c49ba"
    },
    {
      "category": "DATASOURCE",
      "job_config": {},
      "job_id": "e5d9921aabea48c49164722f43b4ccb9",
      "job_name": "res-data-struct",
      "job_type": "DataStruct",
      "platform": "OFFLINE",
      "resource_id": "aa6d657026de42a2927a50400ae69a4b",
      "status": "Succeed",
      "workspace_id": "06a7c49afc00d4972ff1c0113d8c49ba"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
