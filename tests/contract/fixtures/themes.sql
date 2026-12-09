-- Themes: two default "all" themes (light id 1, dark id 2), two limited themes, one permission row.
INSERT INTO themes (id, name, type, is_dark_mode, theme_config) VALUES
 (1, '默认浅色', 'all', 0, '{"bar_icon":{"home_icon":"h"},"applist_icon":{},"quickview_icon":{},"background_img":"","background_color":"#fff","background_position":"","base_color":{"base_500":"#1","base_600":"#2","base_700":"#3"},"selection_img":""}'),
 (2, '默认深色', 'all', 1, '{"bar_icon":{},"applist_icon":{},"quickview_icon":{},"background_img":"","background_color":"#000","background_position":"","base_color":{},"selection_img":""}'),
 (3, '限定浅色', 'limited', 0, '{"bar_icon":{},"applist_icon":{"class_icon":"c"},"quickview_icon":{},"background_img":"bg.png","background_color":"","background_position":"top","base_color":{},"selection_img":"s.png"}'),
 (4, '限定深色', 'limited', 1, '{}');
INSERT INTO theme_permissions (id, student_id, current_theme_id, current_theme_dark_id, theme_permission) VALUES
 (1, '202301010101', 3, 4, '{"theme_id":[3,4]}');
