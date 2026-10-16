# ListResOnlineServiceDetails

根据给定的workspace_id和resource_id及category查询在线服务。

- 云服务：RES（RES）
- 接口版本：v1
- 请求方式：`GET /v2.0/{{project_id}}/workspaces/{{workspace_id}}/resources/{{resource_id}}/service-instance`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --resource_id
    required    string    path    资源id。
  --workspace_id
    required    string    path    工作空间id。
  --category
    required    string    query    服务类别：
    - SERVICE，在线服务
```

## 请求示例

```bash
hcloud RES ListResOnlineServiceDetails --cli-profile=profileName --project_id=value --resource_id=value --workspace_id=value --category=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  is_success
    boolean    是否成功。
  jobs.category
    string    类别。
  jobs.config_info
    string    配置信息。
  jobs.description
    string    描述。
  jobs.job_id
    string    作业id。
  jobs.job_name
    string    作业名称。
  jobs.job_type
    string    作业类型。
  jobs.next_schedule_time
    integer    下次调度时间。
  jobs.platform
    string    平台。
  jobs.resource_id
    string    资源id。
  jobs.schedule
    string    调度参数。
  jobs.status
    string    状态。
  jobs.workspace_id
    string    工作空间id。
  jobs.job_config.nearline_recall_param.time_limit
    boolean    时间过滤。
  jobs.job_config.nearline_recall_param.timeFeature
    string    时间特征。
  jobs.job_config.nearline_recall_param.retainDays
    integer    保留期(天)。
  jobs.job_config.nearline_recall_param.recall_fileds.[N].name
    string    字段名称。
  jobs.job_config.nearline_recall_param.recall_fileds.[N].value
    integer    使用字段值的个数。
  jobs.job_config.nearline_recall_param.itemCF_job_name
    string    物品协同过滤作业名称。
  jobs.job_config.max_recommended_num
    integer    最大候选集个数（所有召回作业需提供此参数）。
  jobs.job_config.match_feature_pairs.[N].user_feature_name
    string    用户特征。
  jobs.job_config.match_feature_pairs.[N].item_feature_name
    string    物品特征。
  jobs.job_config.match_feature_pairs.[N].weight
    number    权重。
  jobs.job_config.match_feature_pairs.[N].match_count
    boolean    匹配个数度量。
  jobs.job_config.striping.nearest_neighborhood
    integer    最近领域个数。
  jobs.job_config.striping.band
    integer    相似程度。
  jobs.job_config.striping.row
    integer    相似距离。
  jobs.job_config.match_type
    string    匹配类型（属性匹配召回作业需提供此参数）：
    - UI，基于用户推荐物品
    - UU，基于用户推荐用户
    - II，基于物品推荐物品
    - IU，基于物品推荐用户
  jobs.job_config.matrix_factorization.implicit_vector_rank
    integer    隐向量维度。
  jobs.job_config.matrix_factorization.regular_param
    number    优化正则化系数。
  jobs.job_config.matrix_factorization.max_iterator_num
    integer    迭代次数。
  jobs.job_config.behavior_frequencys.[N].behavior_type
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
  jobs.job_config.behavior_frequencys.[N].lower_limit
    integer    最小次数。
  jobs.job_config.behavior_frequencys.[N].upper_limit
    integer    最大次数。
  jobs.job_config.behavior_frequencys.[N].time_interval
    integer    时间区间。
  jobs.job_config.file_path
    string    文件路径（人工配置候选集作业需要提供此参数）。
  jobs.job_config.ucb_param.alpha
    number    折中参数。
  jobs.job_config.ucb_param.min_used_num
    integer    最小行为次数。
  jobs.job_config.behavior_gravity.weaken_factor
    number    衰减因子。
  jobs.job_config.behavior_gravity.view_type
    string    行为次数统计方法：
    - pv，访问量
    - uv，独立访客
  jobs.job_config.behavior_gravity.algo_type
    string    算法类型:
    - normal，通用
    - time，时间
  jobs.job_config.category.user_meta_list.[N]
    array<string>    用户特征。
  jobs.job_config.category.item_meta_list.[N]
    array<string>    物品特征。
  jobs.job_config.behavior_logic
    string    行为逻辑过滤（历史行为过滤作业需提供此参数）：
    - AND，同时满足则过滤
    - OR， 满足一个则过滤
  jobs.job_config.features_engineering.user_features.[N].attr.name
    string    名称。
  jobs.job_config.features_engineering.user_features.[N].attr.data_type
    string    数据类型。
  jobs.job_config.features_engineering.user_features.[N].attr.other_uses.[N]
    array<string>    其他用途。
  jobs.job_config.features_engineering.user_features.[N].discrete_method
    string    离散方法：
    - equal_distance_discrete，等距离散
    - user_define_discrete，自定义离散
    - normalize，归一化
    - null，不离散
  jobs.job_config.features_engineering.user_features.[N].params
    object    具体处理参数。
  jobs.job_config.features_engineering.item_features.[N].attr.name
    string    名称。
  jobs.job_config.features_engineering.item_features.[N].attr.data_type
    string    数据类型。
  jobs.job_config.features_engineering.item_features.[N].attr.other_uses.[N]
    array<string>    其他用途。
  jobs.job_config.features_engineering.item_features.[N].discrete_method
    string    离散方法：
    - equal_distance_discrete，等距离散
    - user_define_discrete，自定义离散
    - normalize，归一化
    - null，不离散
  jobs.job_config.features_engineering.item_features.[N].params
    object    具体处理参数。
  jobs.job_config.features_engineering.rank_etl_filter.filter_type
    string    行为去重方式：
    - abs_weight，权重绝对值
    - date，日期
  jobs.job_config.features_engineering.rank_etl_filter.time_type
    string    时间类型：
    - day，天
    - week，周
    - month，月
  jobs.job_config.features_engineering.rank_etl_filter.is_monday_first
    boolean    周一是否是第一天。
  jobs.job_config.sample_param.divide_type
    string    训练集测试集划分方式：
    - TIME，时间比例
    - RAMDOM，个数比例
  jobs.job_config.sample_param.train_rate
    number    训练数据占比。
  jobs.job_config.sample_param.test_rate
    number    测试数据占比。
  jobs.job_config.deep_learning_parameters.initial_parameters.initial_method
    string    初始化方法。
  jobs.job_config.deep_learning_parameters.initial_parameters.mean_value
    number    平均值。
  jobs.job_config.deep_learning_parameters.initial_parameters.standard_deviation
    number    标准差。
  jobs.job_config.deep_learning_parameters.initial_parameters.min_value
    number    最小值。
  jobs.job_config.deep_learning_parameters.initial_parameters.max_value
    number    最大值。
  jobs.job_config.deep_learning_parameters.optimize_parameters.type
    string    优化器类型。
  jobs.job_config.deep_learning_parameters.optimize_parameters.learning_rate
    number    学习率。
  jobs.job_config.deep_learning_parameters.optimize_parameters.initial_accumulator_value
    number    初始梯度累加和。
  jobs.job_config.deep_learning_parameters.optimize_parameters.lambda1
    number    L1正则项系数。
  jobs.job_config.deep_learning_parameters.optimize_parameters.lambda2
    number    L2正则项系数。
  jobs.job_config.deep_learning_parameters.optimize_parameters.epsilon
    number    数值稳定常量。
  jobs.job_config.deep_learning_parameters.optimize_parameters.decay_rate
    number    衰减因子。
  jobs.job_config.deep_learning_parameters.optimize_parameters.decay_steps
    number    衰减步长。
  jobs.job_config.deep_learning_parameters.regular_parameters.l2_regularization
    number    L2正则项系数。
  jobs.job_config.deep_learning_parameters.regular_parameters.regular_loss_compute_mode
    string    正则损失计算方式。
  jobs.job_config.deep_learning_parameters.regular_parameters.embed_l2_regularization
    number    隐向量层L2正则化系数。
  jobs.job_config.deep_learning_parameters.regular_parameters.wide_l2_regularization
    number    wide部分L2正则化系数。
  jobs.job_config.deep_learning_parameters.regular_parameters.structure_l2_regularization
    number    结构化部分L2正则化系数。
  jobs.job_config.deep_learning_parameters.max_iterations
    integer    最大迭代轮数。
  jobs.job_config.deep_learning_parameters.early_stop_iterations
    integer    提前终止训练轮数。
  jobs.job_config.deep_learning_parameters.batch_size
    integer    批量大小。
  jobs.job_config.deep_learning_parameters.dataset_split_parts
    integer    训练数据集切分数量。
  jobs.job_config.deep_learning_parameters.restart_train
    boolean    重新训练。
  jobs.job_config.algorithm_specify_parameters.latent_vector_length
    integer    隐向量长度(DEEPFM需要提供此参数)。
  jobs.job_config.algorithm_specify_parameters.architecture.[N]
    array<integer>    神经网络结构(DEEPFM需要提供此参数)。
  jobs.job_config.algorithm_specify_parameters.active_function
    string    激活函数(DEEPFM需要提供此参数,AutoGroup需要提供此参数)。
  jobs.job_config.algorithm_specify_parameters.value_keep_probability
    number    神经元值保留概率(DEEPFM需要提供此参数,AutoGroup需要提供此参数)。
  jobs.job_config.algorithm_specify_parameters.embed_size.[N]
    array<integer>    各阶隐向量长度(AutoGroup需要提供此参数)。
  jobs.job_config.algorithm_specify_parameters.mlp_architecture.[N]
    array<integer>    神经网络结构(AutoGroup需要提供此参数)。
  jobs.job_config.algorithm_specify_parameters.max_order
    integer    最大交互阶数(AutoGroup需要提供此参数)。
  jobs.job_config.algorithm_specify_parameters.hash_sizes.[N]
    array<integer>    哈希长度(AutoGroup需要提供此参数)。
  jobs.job_config.algorithm_specify_parameters.hash_compensation.[N]
    array<number>    特征交互层惩罚项系数(AutoGroup需要提供此参数)。
  jobs.job_config.algorithm_specify_parameters.use_wide_part
    boolean    使用线性部分(AutoGroup需要提供此参数)。
  jobs.job_config.algorithm_specify_parameters.structure_optimizer.type
    string    优化器类型。
  jobs.job_config.algorithm_specify_parameters.structure_optimizer.learning_rate
    number    学习率。
  jobs.job_config.algorithm_specify_parameters.structure_optimizer.initial_accumulator_value
    number    初始梯度累加和。
  jobs.job_config.algorithm_specify_parameters.structure_optimizer.lambda1
    number    L1正则项系数。
  jobs.job_config.algorithm_specify_parameters.structure_optimizer.lambda2
    number    L2正则项系数。
  jobs.job_config.algorithm_specify_parameters.structure_optimizer.epsilon
    number    数值稳定常量。
  jobs.job_config.algorithm_specify_parameters.structure_optimizer.decay_rate
    number    衰减因子。
  jobs.job_config.algorithm_specify_parameters.structure_optimizer.decay_steps
    number    衰减步长。
  jobs.job_config.algorithm_specify_parameters.merge_multi_hot
    boolean    融合多值特征(AutoGroup需要提供此参数)。
  jobs.job_config.algorithm_specify_parameters.fix_structure
    boolean    固定哈希结构(AutoGroup需要提供此参数)。
  jobs.job_config.load_widetable
    boolean    导入宽表（离线数据导入作业需要提供此参数）。
  jobs.job_config.load_profile
    boolean    导入画像（离线数据导入作业需要提供此参数）。
  jobs.job_config.save_mode
    string    保留已有宽表（离线数据导入作业需要提供此参数）：
    - append，是
    - new，否
    - overwirte，覆盖
  jobs.job_config.indicators.[N].indicator_name
    string    指标名称：
    - clickPVRate，点击PV率
    - clickUVRate，点击UV率
    - customize，自定义
  jobs.job_config.indicators.[N].indicator_params.customize_parameter.alias
    string    别名。
  jobs.job_config.indicators.[N].indicator_params.customize_parameter.behavior_type
    string    行为类型。
  jobs.job_config.indicators.[N].indicator_params.customize_parameter.threshold
    number    阈值。
  jobs.job_config.indicators.[N].indicator_params.customize_parameter.deduplication
    string    去重。
  jobs.job_config.indicators.[N].indicator_params.customize_formula.alias
    string    别名。
  jobs.job_config.indicators.[N].indicator_params.customize_formula.formula
    string    公式。
  jobs.job_config.offline_rank_job_name
    string    离线排序作业名称（在线训练任务需要提供此参数）。
  jobs.job_config.update_interval
    integer    更新周期（在线训练任务需要提供此参数）。
  jobs.job_config.optimizer.type
    string    优化器类型。
  jobs.job_config.optimizer.learning_rate
    number    学习率。
  jobs.job_config.optimizer.initial_accumulator_value
    number    初始梯度累加和。
  jobs.job_config.optimizer.lambda1
    number    L1正则项系数。
  jobs.job_config.optimizer.lambda2
    number    L2正则项系数。
  jobs.job_config.optimizer.epsilon
    number    数值稳定常量。
  jobs.job_config.optimizer.decay_rate
    number    衰减因子。
  jobs.job_config.optimizer.decay_steps
    number    衰减步长。
  jobs.job_config.flows.flow_id
    string    流程id。
  jobs.job_config.flows.attr_pair_rules_filter.[N].attr_pairs.[N].party_a
    string    被推荐对象的属性名。
  jobs.job_config.flows.attr_pair_rules_filter.[N].attr_pairs.[N].party_b
    string    被推荐对象的属性名。
  jobs.job_config.flows.attr_pair_rules_reserve.[N].attr_pairs.[N].party_a
    string    被推荐对象的属性名。
  jobs.job_config.flows.attr_pair_rules_reserve.[N].attr_pairs.[N].party_b
    string    被推荐对象的属性名。
  jobs.job_config.flows.deduplication_list.[N].attributes.[N]
    array<string>    属性。
  jobs.job_config.flows.attribute_info.rank_feature_pairs.[N].feature_name_a
    string    待推荐对象的属性。
  jobs.job_config.flows.attribute_info.rank_feature_pairs.[N].feature_name_b
    string    被推荐对象的属性。
  jobs.job_config.flows.attribute_info.rank_feature_pairs.[N].weight
    number    权重。
  jobs.job_config.flows.attribute_info.numerical_attrs.[N].name
    string    特征名。
  jobs.job_config.flows.attribute_info.numerical_attrs.[N].weight
    number    权重。
  jobs.job_config.flows.attribute_info.num_statistics_type
    string    统计方式：
    - ORDER，顺序
    - ABS，绝对值
  jobs.job_config.flows.bloom_filter_conf.behaviors.[N]
    array<string>    待过滤行为类型。
  jobs.job_config.flows.bloom_filter_conf.interval
    integer    过滤时间。
  jobs.job_config.flows.group_attr
    string    分组打散属性。
  jobs.job_config.flows.pre_deal
    boolean    在排序前去重。
  jobs.job_config.flows.rank_setting
    string    排序配置信息。
  jobs.job_config.flows.rules.table_name
    string    候选集表名。
  jobs.job_config.flows.rules.rule_ratio
    integer    规则占比。
  jobs.job_config.flows.rules.priority
    integer    优先级。
  jobs.job_config.flows.filter_sets.[N]
    array<string>    过滤配置信息。
  jobs.job_config.flows.attr_value_rules_filter.[N].attr_values_a.[N].name
    string    属性名称。
  jobs.job_config.flows.attr_value_rules_filter.[N].attr_values_a.[N].value
    string    属性值。
  jobs.job_config.flows.attr_value_rules_filter.[N].attr_values_b.[N].name
    string    属性名称。
  jobs.job_config.flows.attr_value_rules_filter.[N].attr_values_b.[N].value
    string    属性值。
  jobs.job_config.flows.attr_value_rules_reserve.[N].attr_values_a.[N].name
    string    属性名称。
  jobs.job_config.flows.attr_value_rules_reserve.[N].attr_values_a.[N].value
    string    属性值。
  jobs.job_config.flows.attr_value_rules_reserve.[N].attr_values_b.[N].name
    string    属性名称。
  jobs.job_config.flows.attr_value_rules_reserve.[N].attr_values_b.[N].value
    string    属性值。
  jobs.job_config.flows.ctr_job
    string    排序作业（使用点击率预估时需要提供此参数）。
  jobs.job_config.flows.ratio
    integer    流量占比。
  jobs.job_config.flows.toppings.[N]
    array<string>    需要置顶的候选集列表。
  message
    string    返回消息（请求成功时，不返回此字段）。
  error_code
    string    错误码（请求成功时，不返回此字段）。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "is_success": true,
  "jobs": [
    {
      "category": "SERVICE",
      "description": "",
      "enable": 1,
      "job_config": {
        "flows": [
          {
            "attr_pair_rules_filter": [
              {
                "attr_pairs": [
                  {
                    "party_a": "age",
                    "party_b": "author"
                  },
                  {
                    "party_a": "extend_float",
                    "party_b": "author"
                  }
                ]
              }
            ],
            "attr_pair_rules_reserve": [
              {
                "attr_pairs": [
                  {
                    "party_a": "extend_float",
                    "party_b": "category"
                  }
                ]
              }
            ],
            "attr_value_rules_filter": [
              {
                "attr_values_a": [
                  {
                    "name": "age",
                    "value": "1"
                  }
                ],
                "attr_values_b": [
                  {
                    "name": "author",
                    "value": "2"
                  }
                ]
              }
            ],
            "attr_value_rules_reserve": [
              {
                "attr_values_a": [
                  {
                    "name": "extend_float",
                    "value": "11"
                  }
                ],
                "attr_values_b": [
                  {
                    "name": "author",
                    "value": "22"
                  }
                ]
              }
            ],
            "deduplication_list": [],
            "filter_sets": [
              "f1-FILTER"
            ],
            "model_version": "",
            "rules": [
              {
                "priority": "1",
                "rule_ratio": 100,
                "table_name": "r4-UIREC"
              }
            ]
          }
        ]
      },
      "job_id": "a489f06e41434d5cb7e4776de70824df",
      "job_name": "11",
      "job_type": "infer",
      "platform": "AIP",
      "resource_id": "c27aea2b50004187a36fdbd136368895",
      "smnEnable": 0,
      "status": "PRE_STOP",
      "workspace_id": "a79b01afa69d4ddc943aa3423fc43531"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
