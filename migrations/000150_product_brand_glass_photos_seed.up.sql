-- Source: brand_photos.xlsx, sheet Лист1; 327 combinations, 15 brand codes.
-- Source SHA-256: a76cc9b7a31841b221bd206f4ea3f42dd9d990f3a6dc31a677f8fb17732d7d31
-- Exact code; choose one brand, preferring main-class OEM, then triplex, then lowest ID.
-- Explicit source alias authorized by the user: Lemson -> SL.
-- Existing combinations, including their photos, flags and timestamps, are preserved.
BEGIN;

CREATE TEMP TABLE product_brand_glass_photo_seed_000150 (
	source_row integer NOT NULL UNIQUE,
	brand_code text NOT NULL,
	photo_color public.photo_color NOT NULL,
	is_acoustic boolean NOT NULL,
	has_hud boolean NOT NULL,
	has_full_heat_wire boolean NOT NULL,
	bsz_manufactured boolean NOT NULL,
	PRIMARY KEY (brand_code, photo_color, is_acoustic, has_hud, has_full_heat_wire)
) ON COMMIT DROP;

INSERT INTO product_brand_glass_photo_seed_000150 (
	source_row, brand_code, photo_color, is_acoustic, has_hud,
	has_full_heat_wire, bsz_manufactured
)
VALUES
	-- AGC: 15 combinations.
	(3, 'AGC', 'clear', false, false, false, true),
	(4, 'AGC', 'blue', false, false, false, true),
	(5, 'AGC', 'blue', false, false, true, true),
	(6, 'AGC', 'green', false, false, false, true),
	(7, 'AGC', 'green', false, false, true, true),
	(8, 'AGC', 'green', false, true, false, true),
	(9, 'AGC', 'green', false, true, true, true),
	(10, 'AGC', 'green', true, false, false, true),
	(11, 'AGC', 'green', true, false, true, true),
	(12, 'AGC', 'green', true, true, false, true),
	(13, 'AGC', 'green', true, true, true, true),
	(14, 'AGC', 'athermal', true, false, false, true),
	(15, 'AGC', 'athermal', true, false, true, true),
	(16, 'AGC', 'athermal', true, true, false, true),
	(17, 'AGC', 'athermal', true, true, true, true),
	-- MGC: 36 combinations.
	(19, 'MGC', 'clear', false, false, false, true),
	(20, 'MGC', 'clear', false, false, true, false),
	(21, 'MGC', 'blue', false, false, false, false),
	(22, 'MGC', 'blue', false, false, true, false),
	(23, 'MGC', 'blue', false, true, false, false),
	(24, 'MGC', 'blue', false, true, true, false),
	(25, 'MGC', 'blue', true, false, false, false),
	(26, 'MGC', 'blue', true, false, true, false),
	(27, 'MGC', 'blue', true, true, false, false),
	(28, 'MGC', 'blue', true, true, true, false),
	(29, 'MGC', 'gray', false, false, false, false),
	(30, 'MGC', 'gray', false, false, true, false),
	(31, 'MGC', 'gray', false, true, false, false),
	(32, 'MGC', 'gray', false, true, true, false),
	(33, 'MGC', 'gray', true, false, false, false),
	(34, 'MGC', 'gray', true, false, true, false),
	(35, 'MGC', 'gray', true, true, false, false),
	(36, 'MGC', 'gray', true, true, true, false),
	(37, 'MGC', 'bronze', false, false, false, false),
	(38, 'MGC', 'bronze', false, false, true, false),
	(39, 'MGC', 'green', false, false, false, true),
	(40, 'MGC', 'green', false, false, true, true),
	(41, 'MGC', 'green', false, true, false, true),
	(42, 'MGC', 'green', false, true, true, true),
	(43, 'MGC', 'green', true, false, false, true),
	(44, 'MGC', 'green', true, false, true, true),
	(45, 'MGC', 'green', true, true, false, true),
	(46, 'MGC', 'green', true, true, true, true),
	(47, 'MGC', 'athermal', false, false, false, false),
	(48, 'MGC', 'athermal', false, false, true, false),
	(49, 'MGC', 'athermal', false, true, false, false),
	(50, 'MGC', 'athermal', false, true, true, false),
	(51, 'MGC', 'athermal', true, false, false, true),
	(52, 'MGC', 'athermal', true, false, true, true),
	(53, 'MGC', 'athermal', true, true, false, true),
	(54, 'MGC', 'athermal', true, true, true, true),
	-- БОР: 4 combinations.
	(56, 'БОР', 'clear', false, false, false, true),
	(57, 'БОР', 'clear', false, false, true, false),
	(58, 'БОР', 'green', false, false, false, true),
	(59, 'БОР', 'green', false, false, true, true),
	-- NG: 5 combinations.
	(61, 'NG', 'clear', false, false, false, true),
	(62, 'NG', 'green', false, false, false, true),
	(63, 'NG', 'green', false, false, true, true),
	(64, 'NG', 'green', true, false, false, true),
	(65, 'NG', 'green', true, false, true, true),
	-- BGW: 3 combinations.
	(67, 'BGW', 'green', false, false, false, true),
	(68, 'BGW', 'green', false, false, true, true),
	(69, 'BGW', 'green', true, true, false, true),
	-- BSG: 36 combinations.
	(71, 'BSG', 'clear', false, false, false, true),
	(72, 'BSG', 'clear', false, false, true, true),
	(73, 'BSG', 'blue', false, false, false, false),
	(74, 'BSG', 'blue', false, false, true, false),
	(75, 'BSG', 'blue', false, true, false, false),
	(76, 'BSG', 'blue', false, true, true, false),
	(77, 'BSG', 'blue', true, false, false, false),
	(78, 'BSG', 'blue', true, false, true, false),
	(79, 'BSG', 'blue', true, true, false, false),
	(80, 'BSG', 'blue', true, true, true, false),
	(81, 'BSG', 'gray', false, false, false, false),
	(82, 'BSG', 'gray', false, false, true, false),
	(83, 'BSG', 'gray', false, true, false, false),
	(84, 'BSG', 'gray', false, true, true, false),
	(85, 'BSG', 'gray', true, false, false, false),
	(86, 'BSG', 'gray', true, false, true, false),
	(87, 'BSG', 'gray', true, true, false, false),
	(88, 'BSG', 'gray', true, true, true, false),
	(89, 'BSG', 'bronze', false, false, false, false),
	(90, 'BSG', 'bronze', false, false, true, false),
	(91, 'BSG', 'green', false, false, false, false),
	(92, 'BSG', 'green', false, false, true, false),
	(93, 'BSG', 'green', false, true, false, false),
	(94, 'BSG', 'green', false, true, true, false),
	(95, 'BSG', 'green', true, false, false, false),
	(96, 'BSG', 'green', true, false, true, false),
	(97, 'BSG', 'green', true, true, false, false),
	(98, 'BSG', 'green', true, true, true, false),
	(99, 'BSG', 'athermal', false, false, false, false),
	(100, 'BSG', 'athermal', false, false, true, false),
	(101, 'BSG', 'athermal', false, true, false, false),
	(102, 'BSG', 'athermal', false, true, true, false),
	(103, 'BSG', 'athermal', true, false, false, false),
	(104, 'BSG', 'athermal', true, false, true, false),
	(105, 'BSG', 'athermal', true, true, false, false),
	(106, 'BSG', 'athermal', true, true, true, false),
	-- FYG: 36 combinations.
	(108, 'FYG', 'clear', false, false, false, false),
	(109, 'FYG', 'clear', false, false, true, false),
	(110, 'FYG', 'blue', false, false, false, false),
	(111, 'FYG', 'blue', false, false, true, false),
	(112, 'FYG', 'blue', false, true, false, false),
	(113, 'FYG', 'blue', false, true, true, false),
	(114, 'FYG', 'blue', true, false, false, false),
	(115, 'FYG', 'blue', true, false, true, false),
	(116, 'FYG', 'blue', true, true, false, false),
	(117, 'FYG', 'blue', true, true, true, false),
	(118, 'FYG', 'gray', false, false, false, false),
	(119, 'FYG', 'gray', false, false, true, false),
	(120, 'FYG', 'gray', false, true, false, false),
	(121, 'FYG', 'gray', false, true, true, false),
	(122, 'FYG', 'gray', true, false, false, false),
	(123, 'FYG', 'gray', true, false, true, false),
	(124, 'FYG', 'gray', true, true, false, false),
	(125, 'FYG', 'gray', true, true, true, false),
	(126, 'FYG', 'bronze', false, false, false, false),
	(127, 'FYG', 'bronze', false, false, true, false),
	(128, 'FYG', 'green', false, false, false, false),
	(129, 'FYG', 'green', false, false, true, false),
	(130, 'FYG', 'green', false, true, false, false),
	(131, 'FYG', 'green', false, true, true, false),
	(132, 'FYG', 'green', true, false, false, false),
	(133, 'FYG', 'green', true, false, true, false),
	(134, 'FYG', 'green', true, true, false, false),
	(135, 'FYG', 'green', true, true, true, false),
	(136, 'FYG', 'athermal', false, false, false, false),
	(137, 'FYG', 'athermal', false, false, true, false),
	(138, 'FYG', 'athermal', false, true, false, false),
	(139, 'FYG', 'athermal', false, true, true, false),
	(140, 'FYG', 'athermal', true, false, false, false),
	(141, 'FYG', 'athermal', true, false, true, false),
	(142, 'FYG', 'athermal', true, true, false, false),
	(143, 'FYG', 'athermal', true, true, true, false),
	-- KDM: 4 combinations.
	(145, 'KDM', 'clear', false, false, false, false),
	(146, 'KDM', 'clear', false, false, true, false),
	(147, 'KDM', 'green', false, false, false, false),
	(148, 'KDM', 'green', false, false, true, false),
	-- Lemson: 4 combinations.
	(150, 'Lemson', 'clear', false, false, false, false),
	(151, 'Lemson', 'clear', false, false, true, false),
	(152, 'Lemson', 'green', false, false, false, false),
	(153, 'Lemson', 'green', false, false, true, false),
	-- Pilkington: 36 combinations.
	(155, 'Pilkington', 'clear', false, false, false, false),
	(156, 'Pilkington', 'clear', false, false, true, false),
	(157, 'Pilkington', 'blue', false, false, false, false),
	(158, 'Pilkington', 'blue', false, false, true, false),
	(159, 'Pilkington', 'blue', false, true, false, false),
	(160, 'Pilkington', 'blue', false, true, true, false),
	(161, 'Pilkington', 'blue', true, false, false, false),
	(162, 'Pilkington', 'blue', true, false, true, false),
	(163, 'Pilkington', 'blue', true, true, false, false),
	(164, 'Pilkington', 'blue', true, true, true, false),
	(165, 'Pilkington', 'gray', false, false, false, false),
	(166, 'Pilkington', 'gray', false, false, true, false),
	(167, 'Pilkington', 'gray', false, true, false, false),
	(168, 'Pilkington', 'gray', false, true, true, false),
	(169, 'Pilkington', 'gray', true, false, false, false),
	(170, 'Pilkington', 'gray', true, false, true, false),
	(171, 'Pilkington', 'gray', true, true, false, false),
	(172, 'Pilkington', 'gray', true, true, true, false),
	(173, 'Pilkington', 'bronze', false, false, false, false),
	(174, 'Pilkington', 'bronze', false, false, true, false),
	(175, 'Pilkington', 'green', false, false, false, true),
	(176, 'Pilkington', 'green', false, false, true, true),
	(177, 'Pilkington', 'green', false, true, false, false),
	(178, 'Pilkington', 'green', false, true, true, false),
	(179, 'Pilkington', 'green', true, false, false, true),
	(180, 'Pilkington', 'green', true, false, true, true),
	(181, 'Pilkington', 'green', true, true, false, false),
	(182, 'Pilkington', 'green', true, true, true, false),
	(183, 'Pilkington', 'athermal', false, false, false, true),
	(184, 'Pilkington', 'athermal', false, false, true, true),
	(185, 'Pilkington', 'athermal', false, true, false, false),
	(186, 'Pilkington', 'athermal', false, true, true, false),
	(187, 'Pilkington', 'athermal', true, false, false, false),
	(188, 'Pilkington', 'athermal', true, false, true, false),
	(189, 'Pilkington', 'athermal', true, true, false, false),
	(190, 'Pilkington', 'athermal', true, true, true, false),
	-- Sekurit: 36 combinations.
	(192, 'Sekurit', 'clear', false, false, false, false),
	(193, 'Sekurit', 'clear', false, false, true, false),
	(194, 'Sekurit', 'blue', false, false, false, false),
	(195, 'Sekurit', 'blue', false, false, true, false),
	(196, 'Sekurit', 'blue', false, true, false, false),
	(197, 'Sekurit', 'blue', false, true, true, false),
	(198, 'Sekurit', 'blue', true, false, false, false),
	(199, 'Sekurit', 'blue', true, false, true, false),
	(200, 'Sekurit', 'blue', true, true, false, false),
	(201, 'Sekurit', 'blue', true, true, true, false),
	(202, 'Sekurit', 'gray', false, false, false, false),
	(203, 'Sekurit', 'gray', false, false, true, false),
	(204, 'Sekurit', 'gray', false, true, false, false),
	(205, 'Sekurit', 'gray', false, true, true, false),
	(206, 'Sekurit', 'gray', true, false, false, false),
	(207, 'Sekurit', 'gray', true, false, true, false),
	(208, 'Sekurit', 'gray', true, true, false, false),
	(209, 'Sekurit', 'gray', true, true, true, false),
	(210, 'Sekurit', 'bronze', false, false, false, false),
	(211, 'Sekurit', 'bronze', false, false, true, false),
	(212, 'Sekurit', 'green', false, false, false, false),
	(213, 'Sekurit', 'green', false, false, true, false),
	(214, 'Sekurit', 'green', false, true, false, false),
	(215, 'Sekurit', 'green', false, true, true, false),
	(216, 'Sekurit', 'green', true, false, false, false),
	(217, 'Sekurit', 'green', true, false, true, false),
	(218, 'Sekurit', 'green', true, true, false, false),
	(219, 'Sekurit', 'green', true, true, true, false),
	(220, 'Sekurit', 'athermal', false, false, false, false),
	(221, 'Sekurit', 'athermal', false, false, true, false),
	(222, 'Sekurit', 'athermal', false, true, false, false),
	(223, 'Sekurit', 'athermal', false, true, true, false),
	(224, 'Sekurit', 'athermal', true, false, false, false),
	(225, 'Sekurit', 'athermal', true, false, true, false),
	(226, 'Sekurit', 'athermal', true, true, false, false),
	(227, 'Sekurit', 'athermal', true, true, true, false),
	-- Sisecam: 36 combinations.
	(229, 'Sisecam', 'clear', false, false, false, true),
	(230, 'Sisecam', 'clear', false, false, true, false),
	(231, 'Sisecam', 'blue', false, false, false, false),
	(232, 'Sisecam', 'blue', false, false, true, false),
	(233, 'Sisecam', 'blue', false, true, false, false),
	(234, 'Sisecam', 'blue', false, true, true, false),
	(235, 'Sisecam', 'blue', true, false, false, false),
	(236, 'Sisecam', 'blue', true, false, true, false),
	(237, 'Sisecam', 'blue', true, true, false, false),
	(238, 'Sisecam', 'blue', true, true, true, false),
	(239, 'Sisecam', 'gray', false, false, false, false),
	(240, 'Sisecam', 'gray', false, false, true, false),
	(241, 'Sisecam', 'gray', false, true, false, false),
	(242, 'Sisecam', 'gray', false, true, true, false),
	(243, 'Sisecam', 'gray', true, false, false, false),
	(244, 'Sisecam', 'gray', true, false, true, false),
	(245, 'Sisecam', 'gray', true, true, false, false),
	(246, 'Sisecam', 'gray', true, true, true, false),
	(247, 'Sisecam', 'bronze', false, false, false, false),
	(248, 'Sisecam', 'bronze', false, false, true, false),
	(249, 'Sisecam', 'green', false, false, false, true),
	(250, 'Sisecam', 'green', false, false, true, true),
	(251, 'Sisecam', 'green', false, true, false, false),
	(252, 'Sisecam', 'green', false, true, true, false),
	(253, 'Sisecam', 'green', true, false, false, true),
	(254, 'Sisecam', 'green', true, false, true, true),
	(255, 'Sisecam', 'green', true, true, false, false),
	(256, 'Sisecam', 'green', true, true, true, false),
	(257, 'Sisecam', 'athermal', false, false, false, false),
	(258, 'Sisecam', 'athermal', false, false, true, false),
	(259, 'Sisecam', 'athermal', false, true, false, false),
	(260, 'Sisecam', 'athermal', false, true, true, false),
	(261, 'Sisecam', 'athermal', true, false, false, false),
	(262, 'Sisecam', 'athermal', true, false, true, false),
	(263, 'Sisecam', 'athermal', true, true, false, false),
	(264, 'Sisecam', 'athermal', true, true, true, false),
	-- Splintex: 36 combinations.
	(266, 'Splintex', 'clear', false, false, false, false),
	(267, 'Splintex', 'clear', false, false, true, false),
	(268, 'Splintex', 'blue', false, false, false, false),
	(269, 'Splintex', 'blue', false, false, true, false),
	(270, 'Splintex', 'blue', false, true, false, false),
	(271, 'Splintex', 'blue', false, true, true, false),
	(272, 'Splintex', 'blue', true, false, false, false),
	(273, 'Splintex', 'blue', true, false, true, false),
	(274, 'Splintex', 'blue', true, true, false, false),
	(275, 'Splintex', 'blue', true, true, true, false),
	(276, 'Splintex', 'gray', false, false, false, false),
	(277, 'Splintex', 'gray', false, false, true, false),
	(278, 'Splintex', 'gray', false, true, false, false),
	(279, 'Splintex', 'gray', false, true, true, false),
	(280, 'Splintex', 'gray', true, false, false, false),
	(281, 'Splintex', 'gray', true, false, true, false),
	(282, 'Splintex', 'gray', true, true, false, false),
	(283, 'Splintex', 'gray', true, true, true, false),
	(284, 'Splintex', 'bronze', false, false, false, false),
	(285, 'Splintex', 'bronze', false, false, true, false),
	(286, 'Splintex', 'green', false, false, false, true),
	(287, 'Splintex', 'green', false, false, true, false),
	(288, 'Splintex', 'green', false, true, false, true),
	(289, 'Splintex', 'green', false, true, true, false),
	(290, 'Splintex', 'green', true, false, false, true),
	(291, 'Splintex', 'green', true, false, true, false),
	(292, 'Splintex', 'green', true, true, false, false),
	(293, 'Splintex', 'green', true, true, true, false),
	(294, 'Splintex', 'athermal', false, false, false, false),
	(295, 'Splintex', 'athermal', false, false, true, false),
	(296, 'Splintex', 'athermal', false, true, false, false),
	(297, 'Splintex', 'athermal', false, true, true, false),
	(298, 'Splintex', 'athermal', true, false, false, false),
	(299, 'Splintex', 'athermal', true, false, true, false),
	(300, 'Splintex', 'athermal', true, true, false, false),
	(301, 'Splintex', 'athermal', true, true, true, false),
	-- XYG: 36 combinations.
	(303, 'XYG', 'clear', false, false, false, false),
	(304, 'XYG', 'clear', false, false, true, false),
	(305, 'XYG', 'blue', false, false, false, false),
	(306, 'XYG', 'blue', false, false, true, false),
	(307, 'XYG', 'blue', false, true, false, false),
	(308, 'XYG', 'blue', false, true, true, false),
	(309, 'XYG', 'blue', true, false, false, false),
	(310, 'XYG', 'blue', true, false, true, false),
	(311, 'XYG', 'blue', true, true, false, false),
	(312, 'XYG', 'blue', true, true, true, false),
	(313, 'XYG', 'gray', false, false, false, false),
	(314, 'XYG', 'gray', false, false, true, false),
	(315, 'XYG', 'gray', false, true, false, false),
	(316, 'XYG', 'gray', false, true, true, false),
	(317, 'XYG', 'gray', true, false, false, false),
	(318, 'XYG', 'gray', true, false, true, false),
	(319, 'XYG', 'gray', true, true, false, false),
	(320, 'XYG', 'gray', true, true, true, false),
	(321, 'XYG', 'bronze', false, false, false, false),
	(322, 'XYG', 'bronze', false, false, true, false),
	(323, 'XYG', 'green', false, false, false, true),
	(324, 'XYG', 'green', false, false, true, true),
	(325, 'XYG', 'green', false, true, false, false),
	(326, 'XYG', 'green', false, true, true, false),
	(327, 'XYG', 'green', true, false, false, true),
	(328, 'XYG', 'green', true, false, true, true),
	(329, 'XYG', 'green', true, true, false, true),
	(330, 'XYG', 'green', true, true, true, true),
	(331, 'XYG', 'athermal', false, false, false, false),
	(332, 'XYG', 'athermal', false, false, true, false),
	(333, 'XYG', 'athermal', false, true, false, false),
	(334, 'XYG', 'athermal', false, true, true, false),
	(335, 'XYG', 'athermal', true, false, false, false),
	(336, 'XYG', 'athermal', true, false, true, false),
	(337, 'XYG', 'athermal', true, true, false, false),
	(338, 'XYG', 'athermal', true, true, true, true),
	-- ОСС-кант: 4 combinations.
	(340, 'ОСС-кант', 'clear', false, false, false, false),
	(341, 'ОСС-кант', 'clear', false, false, true, false),
	(342, 'ОСС-кант', 'green', false, false, false, false),
	(343, 'ОСС-кант', 'green', false, false, true, false);

-- Keep brand matching stable between validation and insertion.
LOCK TABLE public.product_brands, public.glass_manufacturing_types IN SHARE MODE;

CREATE TEMP TABLE product_brand_glass_photo_brands_000150 ON COMMIT DROP AS
SELECT DISTINCT ON (source.brand_code)
	source.brand_code, brand.id AS product_brand_id
FROM (SELECT DISTINCT brand_code FROM product_brand_glass_photo_seed_000150) AS source
JOIN public.product_brands AS brand
	ON brand.code = CASE WHEN source.brand_code = 'Lemson' THEN 'SL' ELSE source.brand_code END
LEFT JOIN public.glass_manufacturing_types AS glass_type
	ON glass_type.code = brand.glass_manufacturing_type_code
ORDER BY source.brand_code,
	CASE WHEN brand.product_class_code_main = 'OEM' THEN 0 ELSE 1 END,
	CASE WHEN lower(glass_type.name) = 'триплекс' THEN 0 ELSE 1 END,
	brand.id;

DO $seed$
DECLARE
	match_problems text;
	inserted_count integer;
BEGIN
	SELECT string_agg(
		CASE WHEN source.brand_code = 'Lemson' THEN 'Lemson (code SL)' ELSE source.brand_code END,
		', ' ORDER BY source.brand_code
	)
	INTO match_problems
	FROM (SELECT DISTINCT brand_code FROM product_brand_glass_photo_seed_000150) AS source
	WHERE NOT EXISTS (
		SELECT 1 FROM product_brand_glass_photo_brands_000150 AS resolved
		WHERE resolved.brand_code = source.brand_code
	);

	IF match_problems IS NOT NULL THEN
		RAISE EXCEPTION USING
			ERRCODE = '23514',
			MESSAGE = 'Brand glass photo seed has source codes with no matching brand',
			DETAIL = 'Missing brand codes: ' || match_problems,
			HINT = 'Check exact product_brands.code, including the explicit Lemson to SL mapping, before retrying. OEM is preferred, not required. No source combinations were inserted. Brand names are not used.';
	END IF;

	WITH inserted AS (
		INSERT INTO public.product_brand_glass_photos (
			product_brand_id, photo_color, is_acoustic, has_hud,
			has_full_heat_wire, bsz_manufactured, media_asset_id, is_active
		)
		SELECT
			resolved.product_brand_id, source.photo_color, source.is_acoustic, source.has_hud,
			source.has_full_heat_wire, source.bsz_manufactured, NULL, false
		FROM product_brand_glass_photo_seed_000150 AS source
		JOIN product_brand_glass_photo_brands_000150 AS resolved
			ON resolved.brand_code = source.brand_code
		ORDER BY source.source_row
		ON CONFLICT (product_brand_id, photo_color, is_acoustic, has_hud, has_full_heat_wire)
		DO NOTHING
		RETURNING id
	)
	SELECT count(*) INTO inserted_count FROM inserted;

	RAISE NOTICE 'Brand glass photo seed: % inserted; % existing combinations preserved',
		inserted_count, 327 - inserted_count;
END;
$seed$;

COMMIT;
